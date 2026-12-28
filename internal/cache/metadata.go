package cache

import (
	"container/list"
	"context"
	"fmt"
	"image"
	"math"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
	"weak"

	"aicsiy/internal/archive"
	"aicsiy/internal/decoder"
	"aicsiy/internal/imgmeta"
)

// ImageMeta holds formatted EXIF, photography & file metadata for the Inspector sidebar.
type ImageMeta struct {
	Camera          string // e.g. "Sony ILCE-7M4"
	Lens            string // e.g. "FE 35mm F1.4 GM"
	ISO             string // e.g. "ISO 100"
	Aperture        string // e.g. "f/1.8"
	Shutter         string // e.g. "1/250s"
	FocalLength     string // e.g. "35mm"
	FocalLength35mm string // e.g. "52mm"
	ExposureBias    string // e.g. "+0.3 EV"
	WhiteBalance    string // "auto" / "manual"
	MeteringMode    string // e.g. "Multi-segment"
	Software        string // e.g. "Adobe Photoshop"
	Artist          string // e.g. "Photographer / Copyright"
	DPI             string  // e.g. "300 DPI"
	GPS             string  // e.g. "35.6895° N, 139.6917° E"
	GPSLat          float64 // Signed decimal latitude (+N / -S)
	GPSLon          float64 // Signed decimal longitude (+E / -W)
	HasGPS          bool
	GPSAlt          float64 // Altitude in meters (+ above sea level, - below sea level)
	HasGPSAlt       bool
	DateTaken       string // e.g. "2026-11-29 21:42:10"
	ModTime         string // File modification timestamp from os.Stat
	ColorSpace      string // e.g. "sRGB" / "Adobe RGB"
	HasEXIF         bool
}

// MetaRecord bundles EXIF metadata, extracted Oklab color swatches, and 128-bin RGB/Luma histogram.
type MetaRecord struct {
	Meta     ImageMeta
	Swatches []Swatch
	Hist     Histogram
	MetaDone bool // scheduled or complete
	PalDone  bool // scheduled or complete
}

// MetaRequest limits background work to what the visible drawer uses.
type MetaRequest uint8

const (
	MetaCached    MetaRequest = iota // navigation in progress, serve existing data only
	MetaHistogram                    // adjustments without the information drawer
	MetaAll                          // EXIF, palette and histogram
)

type metaSource struct {
	modified time.Time
	size     int64
}

// A page switch or a preview upgrade can replace pixels without changing the
// source file. Track identity without retaining evicted thumbnail buffers.
type metaThumb struct {
	nrgba weak.Pointer[image.NRGBA]
	rgba  weak.Pointer[image.RGBA]
}

func (id metaThumb) matches(thumb image.Image) bool {
	switch img := thumb.(type) {
	case *image.NRGBA:
		return id.nrgba.Value() == img
	case *image.RGBA:
		return id.rgba.Value() == img
	default:
		return id == (metaThumb{})
	}
}

type metaEntry struct {
	MetaRecord
	source   metaSource
	thumb    metaThumb
	histDone bool // includes transparent images with an invalid histogram
	path     string
	key      string
	lruElem  *list.Element
}

type metaJob struct {
	target  *metaEntry
	ctx     context.Context
	cancel  context.CancelFunc
	started bool
}

type pixelJob struct {
	target  *metaEntry
	thumb   image.Image
	started bool
}

// MetaStore caches EXIF and thumbnail analysis per path with O(1) LRU eviction.
// Only the latest request of each kind can publish, even if an older worker
// finishes after returning to the same path.
type MetaStore struct {
	mu            sync.RWMutex
	records       map[string]*metaEntry
	byRaw         map[string]*metaEntry
	lru           list.List
	meta          *metaJob
	pixels        *pixelJob
	activeWorkers int
	maxWorkers    int
	onUpdate      func()
}

const (
	maxRecords             = 256
	archiveExifHeaderBytes = 256 << 10
	archiveExifFallbackMax = 32 << 20
)

// NewMetaStore creates a new async metadata + palette cache.
func NewMetaStore(onUpdate func()) *MetaStore {
	return &MetaStore{
		records:    make(map[string]*metaEntry),
		byRaw:      make(map[string]*metaEntry),
		maxWorkers: min(max(runtime.GOMAXPROCS(0)/4, 2), 4),
		onUpdate:   onUpdate,
	}
}

func (ms *MetaStore) cancelPixelsLocked() {
	if ms.pixels != nil {
		ms.pixels.target.PalDone = false
		ms.pixels = nil
	}
}

func (ms *MetaStore) cancelExceptLocked(keep *metaEntry) {
	if ms.meta != nil && ms.meta.target != keep {
		ms.meta.cancel()
		ms.meta.target.MetaDone = false
		ms.meta = nil
	}
	if ms.pixels != nil && ms.pixels.target != keep {
		ms.cancelPixelsLocked()
	}
}

func (ms *MetaStore) removeLocked(rec *metaEntry) {
	ms.lru.Remove(rec.lruElem)
	delete(ms.records, rec.key)
	delete(ms.byRaw, rec.path)
}

// Invalidate removes cached metadata and palette records for path so subsequent reads reload fresh data.
func (ms *MetaStore) Invalidate(path string) {
	if path == "" {
		return
	}
	key := cachePathKey(path)
	ms.mu.Lock()
	if rec := ms.records[key]; rec != nil {
		if rec.lruElem == ms.lru.Back() {
			ms.cancelExceptLocked(nil)
		}
		ms.removeLocked(rec)
	}
	ms.mu.Unlock()
}

// CancelInFlight cancels active EXIF reads and queued pixel analysis jobs without
// discarding already-completed cached metadata records.
func (ms *MetaStore) CancelInFlight() {
	ms.mu.Lock()
	ms.cancelExceptLocked(nil)
	ms.mu.Unlock()
}

// Clear drops all cached metadata and palette records and cancels any in-flight EXIF reads.
func (ms *MetaStore) Clear() {
	ms.mu.Lock()
	ms.cancelExceptLocked(nil)
	clear(ms.records)
	clear(ms.byRaw)
	ms.lru.Init()
	ms.mu.Unlock()
}

func (ms *MetaStore) runWorker() {
	for {
		ms.mu.Lock()
		if job := ms.meta; job != nil && !job.started {
			job.started = true
			ms.mu.Unlock()
			meta := ReadEXIFContext(job.ctx, job.target.path)
			job.cancel()
			ms.mu.Lock()
			if ms.meta != job {
				ms.mu.Unlock()
				continue
			}
			job.target.Meta = meta
			ms.meta = nil
		} else if job := ms.pixels; job != nil && !job.started {
			job.started = true
			rec := job.target
			if !rec.histDone {
				ms.mu.Unlock()
				hist := ComputeHistogram(job.thumb)
				ms.mu.Lock()
				if ms.pixels != job {
					ms.mu.Unlock()
					continue
				}
				rec.Hist = hist
				rec.histDone = true
			}
			// An inspector request can upgrade a histogram-only job in flight.
			if rec.PalDone {
				ms.mu.Unlock()
				swatches := ExtractPalette(job.thumb, 5)
				ms.mu.Lock()
				if ms.pixels != job {
					ms.mu.Unlock()
					continue
				}
				rec.Swatches = swatches
			}
			ms.pixels = nil
		} else {
			ms.activeWorkers--
			ms.mu.Unlock()
			return
		}
		cb := ms.onUpdate
		ms.mu.Unlock()
		if cb != nil {
			cb()
		}
	}
}

// Get returns a snapshot and requests EXIF and (when thumb is supplied) pixel analysis.
func (ms *MetaStore) Get(path string, thumb image.Image) MetaRecord {
	return ms.get(path, thumb, metaSource{}, MetaAll)
}

// GetForAsset checks the decoded file version without filesystem I/O on the UI thread.
// A cached-only lookup also retires superseded work without creating a new entry.
func (ms *MetaStore) GetForAsset(path string, asset *decoder.Asset, request MetaRequest) MetaRecord {
	if asset == nil {
		return ms.get(path, nil, metaSource{}, request)
	}
	source := metaSource{modified: asset.SourceModified, size: asset.FileSize}
	rec := ms.get(path, asset.Thumb, source, request)
	if asset.Thumb == nil {
		rec.Hist = Histogram{}
		rec.Swatches = nil
		rec.PalDone = false
	}
	return rec
}

func (ms *MetaStore) get(path string, thumb image.Image, source metaSource, request MetaRequest) MetaRecord {
	if path == "" {
		return MetaRecord{}
	}
	if thumb == (*image.NRGBA)(nil) || thumb == (*image.RGBA)(nil) {
		thumb = nil
	}

	// All queued and active jobs belong to the MRU entry. A repeated frame
	// can use it even while its EXIF or pixel analysis is still running.
	ms.mu.RLock()
	rec := ms.byRaw[path]
	if rec != nil && rec.lruElem == ms.lru.Back() &&
		(source == (metaSource{}) || rec.source == source) &&
		(thumb == nil || rec.thumb.matches(thumb)) &&
		(request != MetaAll || rec.MetaDone && (thumb == nil || rec.PalDone)) &&
		(request == MetaCached || thumb == nil || rec.histDone || ms.pixels != nil) {
		snap := rec.MetaRecord
		ms.mu.RUnlock()
		return snap
	}
	ms.mu.RUnlock()

	key := cachePathKey(path)
	ms.mu.Lock()
	rec = ms.records[key]
	if rec != nil && source != (metaSource{}) && rec.source != (metaSource{}) && rec.source != source {
		ms.removeLocked(rec)
		rec = nil
	}
	ms.cancelExceptLocked(rec)
	if rec == nil {
		if request == MetaCached || request == MetaHistogram && thumb == nil {
			ms.mu.Unlock()
			return MetaRecord{}
		}
		if ms.lru.Len() >= maxRecords {
			ms.removeLocked(ms.lru.Front().Value.(*metaEntry))
		}
		rec = &metaEntry{path: path, key: key}
		rec.lruElem = ms.lru.PushBack(rec)
		ms.records[key] = rec
		ms.byRaw[path] = rec
	} else {
		ms.lru.MoveToBack(rec.lruElem)
	}
	if source != (metaSource{}) {
		rec.source = source
	}
	if thumb != nil && !rec.thumb.matches(thumb) {
		ms.cancelPixelsLocked()
		rec.thumb = metaThumb{}
		switch img := thumb.(type) {
		case *image.NRGBA:
			rec.thumb.nrgba = weak.Make(img)
		case *image.RGBA:
			rec.thumb.rgba = weak.Make(img)
		}
		rec.Hist = Histogram{}
		rec.histDone = false
		rec.Swatches = nil
		rec.PalDone = false
	}

	pending := 0
	if request == MetaAll && !rec.MetaDone {
		rec.MetaDone = true
		ctx, cancel := context.WithCancel(context.Background())
		ms.meta = &metaJob{target: rec, ctx: ctx, cancel: cancel}
		pending++
	}
	if request != MetaCached && thumb != nil {
		needPalette := request == MetaAll && !rec.PalDone
		if needPalette {
			rec.PalDone = true
		}
		if ms.pixels == nil && (!rec.histDone || needPalette) {
			ms.pixels = &pixelJob{target: rec, thumb: thumb}
			pending++
		}
	}

	toSpawn := min(pending, ms.maxWorkers-ms.activeWorkers)
	ms.activeWorkers += toSpawn
	snap := rec.MetaRecord
	ms.mu.Unlock()

	for i := 0; i < toSpawn; i++ {
		go ms.runWorker()
	}
	return snap
}

// ReadEXIF parses EXIF/camera parameters and filesystem metadata from path using zero-dependency imgmeta.
func ReadEXIF(path string) ImageMeta {
	return ReadEXIFContext(context.Background(), path)
}

// ReadEXIFContext parses EXIF/camera parameters and filesystem metadata from path with context cancellation.
// For archive virtual paths, it reads a bounded 256 KiB header first instead of decompressing up to 128 MiB,
// falling back cleanly to a cancellable 32 MiB read only when a non-JPEG container places metadata past 256 KiB.
func ReadEXIFContext(ctx context.Context, path string) ImageMeta {
	var m ImageMeta
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() != nil {
		return m
	}
	var (
		ex imgmeta.Fields
		ok bool
	)
	if archive.IsVirtualPath(path) {
		if entry, found := archive.EntryInfo(path); found && !entry.ModTime.IsZero() {
			m.ModTime = entry.ModTime.Format("2006-01-02 15:04:05")
		}
		data, err := archive.ReadEntryHeader(ctx, path, archiveExifHeaderBytes)
		if err != nil || len(data) == 0 || ctx.Err() != nil {
			return m
		}
		ex, ok = imgmeta.ReadBytes(data)
		// Only fall back past 256 KiB if the header was truncated and format can store trailing EXIF
		// (never for JPEG whose headers precede SOS within the first 256 KiB).
		if !ok && int64(len(data)) >= archiveExifHeaderBytes && ctx.Err() == nil && !isJPEGPrefix(data) {
			if full, ferr := archive.ReadEntry(ctx, path, archiveExifFallbackMax); ferr == nil && len(full) > len(data) && ctx.Err() == nil {
				ex, ok = imgmeta.ReadBytes(full)
			}
		}
	} else {
		f, err := os.Open(path)
		if err != nil {
			return m
		}
		defer f.Close()
		if ctx.Err() != nil {
			return m
		}

		var fileSize int64
		if info, err := f.Stat(); err == nil {
			m.ModTime = info.ModTime().Format("2006-01-02 15:04:05")
			fileSize = info.Size()
		}

		if ctx.Err() != nil {
			return m
		}
		ex, ok = imgmeta.Read(f, fileSize)
	}
	if !ok || ctx.Err() != nil {
		return m
	}

	makeStr := strings.TrimSpace(ex.Make)
	modelStr := strings.TrimSpace(ex.Model)
	if modelStr != "" {
		if makeStr != "" && !strings.HasPrefix(strings.ToLower(modelStr), strings.ToLower(makeStr)) {
			m.Camera = makeStr + " " + modelStr
		} else {
			m.Camera = modelStr
		}
	} else if makeStr != "" {
		m.Camera = makeStr
	}

	lensMake := strings.TrimSpace(ex.LensMake)
	lensModel := strings.TrimSpace(ex.LensModel)
	if lensModel != "" {
		if lensMake != "" && !strings.HasPrefix(strings.ToLower(lensModel), strings.ToLower(lensMake)) {
			m.Lens = lensMake + " " + lensModel
		} else {
			m.Lens = lensModel
		}
	} else if lensMake != "" {
		m.Lens = lensMake
	}

	iso := ex.ISO
	if iso == 0 {
		iso = ex.REI
	}
	if iso > 0 {
		m.ISO = fmt.Sprintf("ISO %d", iso)
	}

	if ex.FNumber > 0 {
		m.Aperture = FormatAperture(ex.FNumber)
	}

	if s := strings.TrimSpace(ex.ExposureTime); s != "" && s != "0" && s != "0/0" {
		if !strings.HasSuffix(s, "s") {
			s += "s"
		}
		m.Shutter = s
	}

	if ex.FocalLength > 0 {
		m.FocalLength = fmt.Sprintf("%.0fmm", math.Round(ex.FocalLength))
	}
	if ex.FocalLength35mm > 0 {
		f35Str := fmt.Sprintf("%dmm", ex.FocalLength35mm)
		if f35Str != m.FocalLength {
			m.FocalLength35mm = f35Str
		}
	}

	if eb := strings.TrimSpace(ex.ExposureBias); eb != "" && eb != "0/0" {
		m.ExposureBias = eb + " EV"
	}

	switch ex.WhiteBalance {
	case 1:
		m.WhiteBalance = "manual"
	case 0:
		if m.Camera != "" || m.ISO != "" || m.Aperture != "" || m.Shutter != "" || m.FocalLength != "" {
			m.WhiteBalance = "auto"
		}
	}
	if mm := strings.TrimSpace(ex.MeteringMode); mm != "" && !strings.EqualFold(mm, "unknown") {
		m.MeteringMode = mm
	}

	m.Software = strings.TrimSpace(ex.Software)
	m.Artist = strings.TrimSpace(ex.Artist)
	if m.Artist == "" {
		m.Artist = strings.TrimSpace(ex.Copyright)
	}
	if ex.XResolution > 0 && ex.ResolutionUnit != 1 {
		dpi := ex.XResolution
		if ex.ResolutionUnit == 3 {
			dpi *= 2.54
		}
		if dpi >= 1 && dpi <= 10000 {
			m.DPI = fmt.Sprintf("%.0f DPI", math.Round(dpi))
		}
	}

	if ex.HasGPS {
		lat, lon := ex.GPSLat, ex.GPSLon
		if (lat != 0 || lon != 0) && !math.IsNaN(lat) && !math.IsNaN(lon) && !math.IsInf(lat, 0) && !math.IsInf(lon, 0) {
			m.HasGPS = true
			m.GPSLat = lat
			m.GPSLon = lon
			absLat, ns := lat, "N"
			if absLat < 0 {
				ns = "S"
				absLat = -absLat
			}
			absLon, ew := lon, "E"
			if absLon < 0 {
				ew = "W"
				absLon = -absLon
			}
			m.GPS = fmt.Sprintf("%.4f°%s, %.4f°%s", absLat, ns, absLon, ew)
		}
	}
	if ex.HasGPSAlt && !math.IsNaN(ex.GPSAlt) && !math.IsInf(ex.GPSAlt, 0) {
		m.HasGPSAlt = true
		m.GPSAlt = ex.GPSAlt
	}

	if !ex.DateTime.IsZero() {
		m.DateTaken = ex.DateTime.Format("2006-01-02 15:04:05")
	}

	switch ex.ColorSpace {
	case 1:
		m.ColorSpace = "sRGB"
	case 2:
		m.ColorSpace = "Adobe RGB"
	case 65535:
		m.ColorSpace = "Uncalibrated"
	}

	m.HasEXIF = m.Camera != "" || m.Lens != "" || m.ISO != "" || m.Aperture != "" || m.Shutter != "" || m.FocalLength != "" || m.DateTaken != "" || m.GPS != "" || m.HasGPSAlt
	return m
}

// MapURL builds an HTTPS map link for the given WGS-84 coordinates and map provider ("osm", "google", "amap").
// Unknown or empty providers default to OpenStreetMap ("osm"). Invalid coordinates return "".
func MapURL(provider string, lat, lon float64) string {
	if math.IsNaN(lat) || math.IsNaN(lon) || math.IsInf(lat, 0) || math.IsInf(lon, 0) {
		return ""
	}
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "google":
		return fmt.Sprintf("https://www.google.com/maps/search/?api=1&query=%.6f,%.6f", lat, lon)
	case "amap":
		// AMap (Gaode) URI specifies longitude first, then latitude: position=lng,lat.
		return fmt.Sprintf("https://uri.amap.com/marker?position=%.6f,%.6f", lon, lat)
	default: // "osm"
		return fmt.Sprintf("https://www.openstreetmap.org/?mlat=%.6f&mlon=%.6f#map=15/%.6f/%.6f", lat, lon, lat, lon)
	}
}

// FormatAperture formats an f-number cleanly (e.g., 1.8 -> "f/1.8", 8.0 -> "f/8").
func FormatAperture(fn float64) string {
	rounded := math.Round(fn*10) / 10
	if math.Abs(rounded-math.Round(rounded)) < 0.01 {
		return fmt.Sprintf("f/%.0f", math.Round(rounded))
	}
	return fmt.Sprintf("f/%.1f", rounded)
}

// FormatAspectRatio returns a recognizable aspect label ("16:9", "3:2", "4:3", "1:1", etc.).
func FormatAspectRatio(w, h int) string {
	if w <= 0 || h <= 0 {
		return "—"
	}
	r := float64(w) / float64(h)
	known := []struct {
		ratio float64
		label string
	}{
		{1.0, "1:1"},
		{16.0 / 9.0, "16:9"},
		{9.0 / 16.0, "9:16"},
		{3.0 / 2.0, "3:2"},
		{2.0 / 3.0, "2:3"},
		{4.0 / 3.0, "4:3"},
		{3.0 / 4.0, "3:4"},
		{16.0 / 10.0, "16:10"},
		{21.0 / 9.0, "21:9"},
		{5.0 / 4.0, "5:4"},
		{4.0 / 5.0, "4:5"},
	}
	for _, k := range known {
		if math.Abs(r-k.ratio) < 0.025 {
			return k.label
		}
	}
	g := gcd(w, h)
	rw, rh := w/g, h/g
	if rw <= 24 && rh <= 24 {
		return fmt.Sprintf("%d:%d", rw, rh)
	}
	return fmt.Sprintf("%.2f:1", r)
}

func isJPEGPrefix(data []byte) bool {
	return len(data) >= 2 && data[0] == 0xFF && data[1] == 0xD8
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 1 {
		return 1
	}
	return a
}
