package bluos

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"strconv"
)

type PlaylistOptions struct {
	Start *int
	End   *int
}

type Playlist struct {
	XMLName  xml.Name `xml:"playlist" json:"-"`
	Name     string   `xml:"name,attr" json:"name,omitempty"`
	Modified int      `xml:"modified,attr" json:"modified"`
	Length   int      `xml:"length,attr" json:"length"`
	ID       int      `xml:"id,attr" json:"id"`
	Shuffle  int      `xml:"shuffle,attr" json:"shuffle"`
	Repeat   int      `xml:"repeat,attr" json:"repeat"`

	Songs []PlaylistSong `xml:"song" json:"songs,omitempty"`
}

type PlaylistSong struct {
	ID      int    `xml:"id,attr" json:"id"`
	Service string `xml:"service,attr" json:"service,omitempty"`
	SongID  string `xml:"songid,attr" json:"songid,omitempty"`

	Title   string `xml:"title" json:"title,omitempty"`
	Artist  string `xml:"art" json:"artist,omitempty"`
	Album   string `xml:"alb" json:"album,omitempty"`
	Fn      string `xml:"fn" json:"fn,omitempty"`
	Quality string `xml:"quality" json:"quality,omitempty"`
}

func (c *Client) Playlist(ctx context.Context, opts PlaylistOptions) (Playlist, error) {
	q := url.Values{}
	if opts.Start != nil {
		q.Set("start", strconv.Itoa(*opts.Start))
	}
	if opts.End != nil {
		q.Set("end", strconv.Itoa(*opts.End))
	}

	return decodeXML[Playlist](c.getRead(ctx, "/Playlist", q))
}

func (c *Client) Clear(ctx context.Context) (Playlist, error) {
	return decodeXML[Playlist](c.getWrite(ctx, "/Clear", nil))
}

func (c *Client) Delete(ctx context.Context, id int) (Playlist, error) {
	if id < 0 {
		return Playlist{}, fmt.Errorf("id out of range: %d", id)
	}
	q := url.Values{}
	q.Set("id", strconv.Itoa(id))

	return decodeXML[Playlist](c.getWrite(ctx, "/Delete", q))
}

func (c *Client) Move(ctx context.Context, oldID, newID int) (Playlist, error) {
	if oldID < 0 || newID < 0 {
		return Playlist{}, fmt.Errorf("id out of range: old=%d new=%d", oldID, newID)
	}
	q := url.Values{}
	q.Set("old", strconv.Itoa(oldID))
	q.Set("new", strconv.Itoa(newID))

	return decodeXML[Playlist](c.getWrite(ctx, "/Move", q))
}

type SaveResponse struct {
	XMLName xml.Name `xml:"saved" json:"-"`
	Entries int      `xml:"entries" json:"entries"`
}

func (c *Client) Save(ctx context.Context, name string) (SaveResponse, error) {
	if name == "" {
		return SaveResponse{}, fmt.Errorf("missing name")
	}
	q := url.Values{}
	q.Set("name", name)

	return decodeXML[SaveResponse](c.getWrite(ctx, "/Save", q))
}
