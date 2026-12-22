package service

import (
	"encoding/json"
	"net/url"
	"strings"
)

const SettingKeyRedeemShop = "redeem_shop"

// CustomMenuItem represents a user-configured custom menu entry.
type CustomMenuItem struct {
	ID             string `json:"id"`
	Label          string `json:"label"`
	IconSVG        string `json:"icon_svg"`
	URL            string `json:"url"`
	PageSlug       string `json:"page_slug,omitempty"`
	Visibility     string `json:"visibility"` // "user" or "admin"
	SortOrder      int    `json:"sort_order"`
	HideOpenButton bool   `json:"hide_open_button,omitempty"`
}

// LegacyMenuID keeps existing bookmarks and member visibility preferences working.
// Only the server may assign it when importing a former shop entry.
type RedeemShopSettings struct {
	Enabled        bool   `json:"enabled"`
	URL            string `json:"url"`
	HideOpenButton bool   `json:"hide_open_button"`
	LegacyMenuID   string `json:"legacy_menu_id,omitempty"`
}

func (shop RedeemShopSettings) Valid() bool {
	if shop.URL == "" {
		return !shop.Enabled
	}
	u, err := url.Parse(shop.URL)
	return len(shop.URL) <= 2048 && err == nil && u.User == nil && u.Hostname() != "" &&
		(u.Scheme == "http" || u.Scheme == "https") && !strings.ContainsAny(shop.URL, "\\\r\n\t")
}

// Read-only projection, including during a standby boot. The next settings
// save stores both values together. A disabled shop never falls back to a menu.
func resolveRedeemShop(values map[string]string) (RedeemShopSettings, string) {
	raw := values[SettingKeyCustomMenuItems]
	if saved := values[SettingKeyRedeemShop]; saved != "" {
		var shop RedeemShopSettings
		if json.Unmarshal([]byte(saved), &shop) != nil || !shop.Valid() {
			return RedeemShopSettings{}, raw
		}
		return shop, raw
	}
	var entries []json.RawMessage
	if json.Unmarshal([]byte(raw), &entries) != nil {
		return RedeemShopSettings{}, raw
	}
	var selected CustomMenuItem
	index := -1
	for i, entry := range entries {
		var item CustomMenuItem
		if json.Unmarshal(entry, &item) != nil || item.Visibility != "user" || strings.TrimSpace(item.Label) != "兑换码购买" || item.PageSlug != "" {
			continue
		}
		item.URL = strings.TrimSpace(item.URL)
		if !(RedeemShopSettings{Enabled: true, URL: item.URL}).Valid() || (index >= 0 && item.SortOrder >= selected.SortOrder) {
			continue
		}
		selected, index = item, i
	}
	if index < 0 {
		return RedeemShopSettings{}, raw
	}
	rest, err := json.Marshal(append(entries[:index], entries[index+1:]...))
	if err != nil {
		return RedeemShopSettings{}, raw
	}
	return RedeemShopSettings{Enabled: true, URL: selected.URL, HideOpenButton: selected.HideOpenButton, LegacyMenuID: selected.ID}, string(rest)
}
