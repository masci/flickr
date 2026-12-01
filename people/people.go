package people

import (
	"strconv"

	"gopkg.in/masci/flickr.v3"
)

type Photo struct {
	DateTaken      string `xml:"datetaken,attr"`
	DateUpload     string `xml:"dateupload,attr"`
	Description    string `xml:"description"`
	Geo            string `xml:"geo,attr"`
	Latitude       string `xml:"latitude,attr"`  // geo extra; "0" when not geotagged
	Longitude      string `xml:"longitude,attr"` // geo extra
	Accuracy       string `xml:"accuracy,attr"`  // geo extra, 1 (world) to 16 (street)
	IconServer     string `xml:"iconserver,attr"`
	Id             string `xml:"id,attr"`
	IsFamily       bool   `xml:"isfamily,attr"`
	IsFriend       bool   `xml:"isfriend,attr"`
	IsPublic       bool   `xml:"ispublic,attr"`
	LastUpdate     string `xml:"lastupdate,attr"`
	License        string `xml:"license,attr"`
	MachineTags    string `xml:"machine_tags,attr"`
	Media          string `xml:"media,attr"`
	OriginalFormat string `xml:"originalformat,attr"`
	Owner          string `xml:"owner,attr"`
	OwnerName      string `xml:"ownername,attr"`
	PathAlias      string `xml:"pathalias,attr"`
	Secret         string `xml:"secret,attr"`
	Server         string `xml:"server,attr"`
	Tags           string `xml:"tags,attr"`
	Title          string `xml:"title,attr"`
	URLB           string `xml:"url_b,attr"`  // large 1024
	URLC           string `xml:"url_c,attr"`  // medium 800
	URLF           string `xml:"url_f,attr"`  // extra large 4096 (2:1 aspect ratio only)
	URLH           string `xml:"url_h,attr"`  // large 1600
	URLK           string `xml:"url_k,attr"`  // large 2048
	URL3K          string `xml:"url_3k,attr"` // extra large 3072
	URL4K          string `xml:"url_4k,attr"` // extra large 4096
	URL5K          string `xml:"url_5k,attr"` // extra large 5120
	URL6K          string `xml:"url_6k,attr"` // extra large 6144
	URLL           string `xml:"url_l,attr"`  // large (deprecated, use URLB)
	URLM           string `xml:"url_m,attr"`  // medium 500
	URLN           string `xml:"url_n,attr"`  // small 320
	URLO           string `xml:"url_o,attr"`  // original
	URLQ           string `xml:"url_q,attr"`  // large square 150
	URLS           string `xml:"url_s,attr"`  // small square 75
	URLSQ          string `xml:"url_sq,attr"` // small square 75 (duplicate of URLS)
	URLT           string `xml:"url_t,attr"`  // thumbnail 100
	URLW           string `xml:"url_w,attr"`  // small 400
	URLZ           string `xml:"url_z,attr"`  // medium 640
	Views          string `xml:"views,attr"`
}

type Photos struct {
	Page    int     `xml:"page,attr"`
	Pages   int     `xml:"pages,attr"`
	PerPage int     `xml:"perpage,attr"`
	Total   int     `xml:"total,attr"`
	Photos  []Photo `xml:"photo"`
}

type User struct {
	Id        string   `xml:"id,attr"`
	Nsid      string   `xml:"nsid,attr"`
	Usernames []string `xml:"username"`
}

type GetPhotosResponse struct {
	flickr.BasicResponse
	Photos Photos `xml:"photos"`
}

type FindByUsernameResponse struct {
	flickr.BasicResponse
	User User `xml:"user"`
}

type SafetyLevel int

const (
	NoSafetySpecified SafetyLevel = iota
	Safe
	Moderate
	Restricted
)

type ContentType int

const (
	NoContentTypeSpecified ContentType = iota
	PhotosOnly
	ScreenShotsOnly
	OtherOnly
	PhotosAndScreenshots
	ScreenShotsAndOther
	PhotosAndOther
	All
)

type PrivacyFilterType int

const (
	NoPrivacyFilterSpecified PrivacyFilterType = iota
	Public
	Friends
	Family
	FriendsAndFamily
	Private
)

type GetPhotosOptionalArgs struct {
	SafeSearch    SafetyLevel       // optional, set to NoneSpecified to ignore
	MinUploadDate string            // optional, set to "" to ignore. mysql datetime
	MaxUploadDate string            // optional, set to "" to ignore. mysql datetime
	MinTakenDate  string            // optional, set to "" to ignore. mysql datetime
	MaxTakenDate  string            // optional, set to "" to ignore. mysql datetime
	ContentType   ContentType       // optional, set to NoneSpecified to ignore
	PrivacyFilter PrivacyFilterType // optional, set to NoneSpecified to ignore
	Extras        string            // optional, set to "" to ignore. comma separated string.
	PerPage       int               // 0 to ignore
	Page          int               // 0 to ignore
}

func GetPhotos(client *flickr.FlickrClient,
	userId string, opts GetPhotosOptionalArgs) (*GetPhotosResponse, error) {
	client.Init()
	client.EndpointUrl = flickr.API_ENDPOINT
	client.Args.Set("method", "flickr.people.getPhotos")
	client.Args.Set("user_id", userId)
	if opts.SafeSearch != NoSafetySpecified {
		client.Args.Set("safe_search", strconv.Itoa(int(opts.SafeSearch)))
	}
	if opts.MinUploadDate != "" {
		client.Args.Set("min_upload_date", opts.MinUploadDate)
	}
	if opts.MaxUploadDate != "" {
		client.Args.Set("min_upload_date", opts.MaxUploadDate)
	}
	if opts.MinTakenDate != "" {
		client.Args.Set("min_taken_date", opts.MinTakenDate)
	}
	if opts.MaxTakenDate != "" {
		client.Args.Set("max_taken_date", opts.MaxTakenDate)
	}
	if opts.ContentType != NoContentTypeSpecified {
		client.Args.Set("content_type", strconv.Itoa(int(opts.ContentType)))
	}
	if opts.PrivacyFilter != NoPrivacyFilterSpecified {
		client.Args.Set("privacy_filter", strconv.Itoa(int(opts.PrivacyFilter)))
	}
	if opts.PerPage != 0 {
		client.Args.Set("per_page", strconv.Itoa(opts.PerPage))
	}
	if opts.Page != 0 {
		client.Args.Set("page", strconv.Itoa(opts.Page))
	}
	if opts.Extras != "" {
		client.Args.Set("extras", opts.Extras)
	}
	client.OAuthSign()

	response := &GetPhotosResponse{}
	err := flickr.DoGet(client, response)
	return response, err
}

func FindByUsername(client *flickr.FlickrClient, username string) (*FindByUsernameResponse, error) {
	client.Init()
	client.EndpointUrl = flickr.API_ENDPOINT
	client.Args.Set("method", "flickr.people.findByUsername")
	client.Args.Set("username", username)
	client.OAuthSign()

	response := &FindByUsernameResponse{}
	err := flickr.DoGet(client, response)
	return response, err
}
