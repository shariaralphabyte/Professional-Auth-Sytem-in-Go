package security

import (
	"net/http"
	"regexp"
	"strings"
)

// DeviceInfo contains parsed device information from User-Agent
type DeviceInfo struct {
	DeviceName string
	DeviceType string
	Browser    string
	OS         string
	UserAgent  string
}

// ParseUserAgent extracts device information from User-Agent header
func ParseUserAgent(r *http.Request) *DeviceInfo {
	ua := r.Header.Get("User-Agent")
	
	info := &DeviceInfo{
		UserAgent:  ua,
		DeviceName: "Unknown Device",
		DeviceType: "desktop",
		Browser:    "Unknown Browser",
		OS:         "Unknown OS",
	}

	// Parse browser
	info.Browser = parseBrowser(ua)
	
	// Parse OS
	info.OS = parseOS(ua)
	
	// Parse device type
	info.DeviceType = parseDeviceType(ua)
	
	// Generate device name
	info.DeviceName = generateDeviceName(info)

	return info
}

func parseBrowser(ua string) string {
	browsers := map[string]string{
		"Edg":     "Edge",
		"Chrome":  "Chrome",
		"Safari":  "Safari",
		"Firefox": "Firefox",
		"Opera":   "Opera",
		"MSIE":    "Internet Explorer",
		"Trident": "Internet Explorer",
	}

	for key, name := range browsers {
		if strings.Contains(ua, key) {
			// Extract version if possible
			re := regexp.MustCompile(key + `/(\d+)`)
			if matches := re.FindStringSubmatch(ua); len(matches) > 1 {
				return name + " " + matches[1]
			}
			return name
		}
	}

	return "Unknown Browser"
}

func parseOS(ua string) string {
	oses := map[string]string{
		"Windows NT 10.0": "Windows 10",
		"Windows NT 6.3":  "Windows 8.1",
		"Windows NT 6.2":  "Windows 8",
		"Windows NT 6.1":  "Windows 7",
		"Mac OS X":        "macOS",
		"Android":         "Android",
		"Linux":           "Linux",
		"iPhone":          "iOS",
		"iPad":            "iPadOS",
	}

	for key, name := range oses {
		if strings.Contains(ua, key) {
			// Extract version for mobile OS
			if name == "Android" {
				re := regexp.MustCompile(`Android (\d+\.?\d*)`)
				if matches := re.FindStringSubmatch(ua); len(matches) > 1 {
					return name + " " + matches[1]
				}
			}
			if name == "iOS" || name == "iPadOS" {
				re := regexp.MustCompile(`OS (\d+_\d+)`)
				if matches := re.FindStringSubmatch(ua); len(matches) > 1 {
					version := strings.Replace(matches[1], "_", ".", -1)
					return name + " " + version
				}
			}
			return name
		}
	}

	return "Unknown OS"
}

func parseDeviceType(ua string) string {
	if strings.Contains(ua, "Mobile") || strings.Contains(ua, "Android") {
		return "mobile"
	}
	if strings.Contains(ua, "Tablet") || strings.Contains(ua, "iPad") {
		return "tablet"
	}
	return "desktop"
}

func generateDeviceName(info *DeviceInfo) string {
	return info.Browser + " on " + info.OS
}

// GetClientIP extracts the real client IP from the request
func GetClientIP(r *http.Request) string {
	// Check X-Forwarded-For header
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx]
	}

	return ip
}
