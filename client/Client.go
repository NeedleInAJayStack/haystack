package client

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	stdio "io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/NeedleInAJayStack/haystack"
	"github.com/NeedleInAJayStack/haystack/io"
)

// Client models a client connection to a server using the Haystack API.
type Client struct {
	clientHTTP clientHTTP
	method     ClientMethod
	uri        string
	username   string
	password   string
	auth       string
}

var encoding = base64.RawURLEncoding
var userAgent = "Go-haystack-client"

// NewClient creates a Client with a one-minute HTTP timeout.
func NewClient(uri string, username string, password string) (*Client, error) {
	timeout, _ := time.ParseDuration("1m")
	return NewClientFromHTTP(uri, username, password, &http.Client{Timeout: timeout})
}

// NewClientFromHTTP creates a new Client object.
// If a nil `httpClient` is passed, the DefaultClient is used.
func NewClientFromHTTP(uri string, username string, password string, httpClient *http.Client) (*Client, error) {
	parsedURI, err := url.Parse(uri)
	if err != nil || (parsedURI.Scheme != "http" && parsedURI.Scheme != "https") || parsedURI.Hostname() == "" {
		return nil, fmt.Errorf("invalid Haystack server URI %q: expected an absolute http or https URL", uri)
	}

	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	if !strings.HasSuffix(uri, "/") {
		uri = uri + "/"
	}

	return &Client{
		clientHTTP: &clientHTTPImpl{httpClient},
		uri:        uri,
		username:   username,
		password:   password,
		auth:       "",
	}, nil
}

// Open simply opens and authenticates the connection.
func (client *Client) Open(ctx context.Context) error {
	auth, err := client.getAuthHeader(ctx)
	if err != nil {
		return err
	}
	client.auth = auth
	return nil
}

// About calls the 'about' op.
func (client *Client) About(ctx context.Context) (haystack.Dict, error) {
	var result haystack.Grid
	var err error
	switch client.method {
	case Get:
		result, err = client.get(ctx, "about", map[string]haystack.Val{})
	default:
		result, err = client.post(ctx, "about", haystack.EmptyGrid())
	}
	if err != nil {
		return haystack.Dict{}, err
	}
	return result.RowAt(0).ToDict(), nil
}

// Close closes and de-authenticates the client
func (client *Client) Close(ctx context.Context) error {
	var err error
	switch client.method {
	case Get:
		return errors.New("'close' op does not support GET method")
	default:
		_, err = client.post(ctx, "close", haystack.EmptyGrid())
	}
	return err
}

// Defs calls the 'defs' op.
func (client *Client) Defs(ctx context.Context) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return client.get(ctx, "defs", map[string]haystack.Val{})
	default:
		return client.post(ctx, "defs", haystack.EmptyGrid())
	}
}

// DefsWithFilter calls the 'defs' op with a filter grid.
func (client *Client) DefsWithFilter(ctx context.Context, filter string, limit int) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return client.get(ctx, "defs", filterParams(filter, limit))
	default:
		return client.post(ctx, "defs", filterGrid(filter, limit))
	}
}

// Libs calls the 'libs' op.
func (client *Client) Libs(ctx context.Context) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return client.get(ctx, "libs", map[string]haystack.Val{})
	default:
		return client.post(ctx, "libs", haystack.EmptyGrid())
	}
}

// LibsWithFilter calls the 'libs' op with a filter grid.
func (client *Client) LibsWithFilter(ctx context.Context, filter string, limit int) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return client.get(ctx, "libs", filterParams(filter, limit))
	default:
		return client.post(ctx, "libs", filterGrid(filter, limit))
	}
}

// Ops calls the 'ops' op.
func (client *Client) Ops(ctx context.Context) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return client.get(ctx, "ops", map[string]haystack.Val{})
	default:
		return client.post(ctx, "ops", haystack.EmptyGrid())
	}
}

// OpsWithFilter calls the 'ops' op with a filter grid.
func (client *Client) OpsWithFilter(ctx context.Context, filter string, limit int) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return client.get(ctx, "ops", filterParams(filter, limit))
	default:
		return client.post(ctx, "ops", filterGrid(filter, limit))
	}
}

// Filetypes calls the 'filetypes' op.
func (client *Client) Filetypes(ctx context.Context) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return client.get(ctx, "filetypes", map[string]haystack.Val{})
	default:
		return client.post(ctx, "filetypes", haystack.EmptyGrid())
	}
}

// FiletypesWithFilter calls the 'filetypes' op with a filter grid.
func (client *Client) FiletypesWithFilter(ctx context.Context, filter string, limit int) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return client.get(ctx, "filetypes", filterParams(filter, limit))
	default:
		return client.post(ctx, "filetypes", filterGrid(filter, limit))
	}
}

// Read calls the 'read' op with a filter and no result limit.
func (client *Client) Read(ctx context.Context, filter string) (haystack.Grid, error) {
	return client.readLimit(ctx, filter, 0)
}

// ReadLimit calls the 'read' op with a filter and a result limit.
func (client *Client) ReadLimit(ctx context.Context, filter string, limit int) (haystack.Grid, error) {
	return client.readLimit(ctx, filter, limit)
}

func (client *Client) readLimit(ctx context.Context, filter string, limit int) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return client.get(ctx, "read", filterParams(filter, limit))
	default:
		return client.post(ctx, "read", filterGrid(filter, limit))
	}
}

// ReadByIds calls the 'read' op with the input ids.
func (client *Client) ReadByIds(ctx context.Context, ids []haystack.Ref) (haystack.Grid, error) {
	switch client.method {
	case Get:
		if len(ids) > 1 {
			return haystack.EmptyGrid(), errors.New("'read' op only supports single-ref requests on GET method")
		}
		if len(ids) == 0 {
			return haystack.EmptyGrid(), nil
		}
		return client.get(ctx, "read", map[string]haystack.Val{"id": ids[0]})
	default:
		gb := haystack.NewGridBuilder()
		gb.AddColNoMeta("id")
		for _, id := range ids {
			gb.AddRow([]haystack.Val{id})
		}
		return client.post(ctx, "read", gb.ToGrid())
	}
}

// Nav calls the 'nav' op to navigate a project for learning and discovery
func (client *Client) Nav(ctx context.Context, navId haystack.Val) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return client.get(ctx, "nav", map[string]haystack.Val{"navId": navId})
	default:
		gb := haystack.NewGridBuilder()
		gb.AddColNoMeta("navId")
		gb.AddRow([]haystack.Val{navId})
		return client.post(ctx, "nav", gb.ToGrid())
	}
}

// WatchSubCreate calls the 'watchSub' op to create a new subscription. If `lease` is 0 or less, no lease is added
// to the subscription
func (client *Client) WatchSubCreate(
	ctx context.Context,
	watchDis string,
	lease haystack.Number,
	ids []haystack.Ref,
) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return haystack.EmptyGrid(), errors.New("'watchSub' op does not support GET method")
	default:
		meta := map[string]haystack.Val{"watchDis": haystack.NewStr(watchDis)}
		if lease.Float() > 0 {
			meta["lease"] = lease
		}

		gb := haystack.NewGridBuilder()
		gb.AddMeta(meta)
		gb.AddColNoMeta("ids")
		for _, id := range ids {
			gb.AddRow([]haystack.Val{id})
		}
		return client.post(ctx, "watchSub", gb.ToGrid())
	}
}

// WatchSubAdd calls the 'watchSub' op to add to an existing subscription. If `lease` is 0 or less, no lease is added
// to the subscription.
func (client *Client) WatchSubAdd(
	ctx context.Context,
	watchId string,
	lease haystack.Number,
	ids []haystack.Ref,
) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return haystack.EmptyGrid(), errors.New("'watchSub' op does not support GET method")
	default:
		meta := map[string]haystack.Val{"watchId": haystack.NewStr(watchId)}
		if lease.Float() > 0 {
			meta["lease"] = lease
		}

		gb := haystack.NewGridBuilder()
		gb.AddMeta(meta)
		gb.AddColNoMeta("ids")
		for _, id := range ids {
			gb.AddRow([]haystack.Val{id})
		}
		return client.post(ctx, "watchSub", gb.ToGrid())
	}
}

// WatchUnsub calls the 'watchUnsub' op to delete or remove entities from a existing subscription. If `lease` is 0
// or less, no lease is added to the subscription.
func (client *Client) WatchUnsub(
	ctx context.Context,
	watchId string,
	ids []haystack.Ref,
) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return haystack.EmptyGrid(), errors.New("'watchUnsub' op does not support GET method")
	default:
		meta := map[string]haystack.Val{"watchId": haystack.NewStr(watchId)}
		if len(ids) <= 0 {
			meta["close"] = haystack.NewMarker()
		}

		gb := haystack.NewGridBuilder()
		gb.AddMeta(meta)
		gb.AddColNoMeta("ids")
		for _, id := range ids {
			gb.AddRow([]haystack.Val{id})
		}
		return client.post(ctx, "watchUnsub", gb.ToGrid())
	}
}

// WatchPoll calls the 'watchPoll' op to poll values of a subscription.
func (client *Client) WatchPoll(
	ctx context.Context,
	watchId string,
	refresh bool,
) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return haystack.EmptyGrid(), errors.New("'watchPoll' op does not support GET method")
	default:
		meta := map[string]haystack.Val{"watchId": haystack.NewStr(watchId)}
		if refresh {
			meta["refresh"] = haystack.NewMarker()
		}

		gb := haystack.NewGridBuilder()
		gb.AddMeta(meta)
		return client.post(ctx, "watchPoll", gb.ToGrid())
	}
}

// PointWriteStatus calls the 'pointWrite' op to query the point write priority array status for the input id.
func (client *Client) PointWriteStatus(ctx context.Context, id haystack.Ref) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return haystack.EmptyGrid(), errors.New("'pointWrite' op does not support GET method")
	default:
		gb := haystack.NewGridBuilder()
		gb.AddColNoMeta("id")
		gb.AddRow([]haystack.Val{id})
		return client.post(ctx, "pointWrite", gb.ToGrid())
	}
}

// PointWrite calls the 'pointWrite' op to write the val to the given point.
func (client *Client) PointWrite(
	ctx context.Context,
	id haystack.Ref,
	level int,
	val haystack.Val,
	who string,
	duration haystack.Number,
) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return haystack.EmptyGrid(), errors.New("'pointWrite' op does not support GET method")
	default:
		gb := haystack.NewGridBuilder()
		gb.AddColNoMeta("id")
		gb.AddColNoMeta("level")
		gb.AddColNoMeta("val")
		gb.AddColNoMeta("who")
		gb.AddColNoMeta("duration")
		gb.AddRow([]haystack.Val{
			id,
			haystack.NewNumber(float64(level), ""),
			val,
			haystack.NewStr(who),
			duration,
		})
		return client.post(ctx, "pointWrite", gb.ToGrid())
	}
}

// HisReadAbsDate calls the 'hisRead' op with an input absolute Date range.
func (client *Client) HisReadAbsDate(ctx context.Context, id haystack.Ref, from haystack.Date, to haystack.Date) (haystack.Grid, error) {
	rangeString := from.ToZinc() + "," + to.ToZinc()
	return client.HisRead(ctx, id, rangeString)
}

// HisReadAbsDateTime calls the 'hisRead' op with an input absolute DateTime range.
func (client *Client) HisReadAbsDateTime(ctx context.Context, id haystack.Ref, from haystack.DateTime, to haystack.DateTime) (haystack.Grid, error) {
	rangeString := from.ToZinc() + "," + to.ToZinc()
	return client.HisRead(ctx, id, rangeString)
}

// HisRead calls the 'hisRead' op with the given range string. See Haystack API docs for accepted rangeString values.
func (client *Client) HisRead(ctx context.Context, id haystack.Ref, rangeString string) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return client.get(ctx, "hisRead", map[string]haystack.Val{"id": id, "range": haystack.NewStr(rangeString)})
	default:
		gb := haystack.NewGridBuilder()
		gb.AddColNoMeta("id")
		gb.AddColNoMeta("range")
		gb.AddRow([]haystack.Val{
			id,
			haystack.NewStr(rangeString),
		})
		return client.post(ctx, "hisRead", gb.ToGrid())
	}
}

// HisWrite calls the 'hisWrite' op with the given id and Dicts of history items. Only the "ts" and "val" fields from
// the history items are included.
func (client *Client) HisWrite(ctx context.Context, id haystack.Ref, hisItems []haystack.Dict) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return haystack.EmptyGrid(), errors.New("'hisWrite' op does not support GET method")
	default:
		gb := haystack.NewGridBuilder()
		gb.AddMetaVal("id", id)
		gb.AddColNoMeta("ts")
		gb.AddColNoMeta("val")
		gb.AddRowDicts(hisItems)
		return client.post(ctx, "hisWrite", gb.ToGrid())
	}
}

// InvokeAction calls the 'invokeAction' op with the given id, action name, and arguments.
func (client *Client) InvokeAction(ctx context.Context, id haystack.Ref, action string, args map[string]haystack.Val) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return haystack.EmptyGrid(), errors.New("'invokeAction' op does not support GET method")
	default:
		gb := haystack.NewGridBuilder()
		gb.AddMetaVal("id", id)
		gb.AddMetaVal("action", haystack.NewStr(action))

		rowVals := []haystack.Val{}
		for name, val := range args {
			gb.AddColNoMeta(name)
			rowVals = append(rowVals, val)
		}
		gb.AddRow(rowVals)
		return client.post(ctx, "invokeAction", gb.ToGrid())
	}
}

// Eval calls the 'eval' op to evaluate a vendor specific expression.
func (client *Client) Eval(ctx context.Context, expr string) (haystack.Grid, error) {
	switch client.method {
	case Get:
		return haystack.EmptyGrid(), errors.New("'eval' op does not support GET method")
	default:
		gb := haystack.NewGridBuilder()
		gb.AddColNoMeta("expr")
		gb.AddRow([]haystack.Val{haystack.NewStr(expr)})
		return client.post(ctx, "eval", gb.ToGrid())
	}
}

// post executes the given operation. The request grid is posted to the client URI and the response is parsed as a grid.
func (client *Client) post(ctx context.Context, op string, reqGrid haystack.Grid) (haystack.Grid, error) {
	reqBody := reqGrid.ToZinc()

	reqReader := strings.NewReader(reqBody)
	req, err := http.NewRequestWithContext(ctx, "POST", client.uri+op, reqReader)
	if err != nil {
		return haystack.EmptyGrid(), err
	}
	setStandardHeaders(req, client.auth)
	resp, err := client.clientHTTP.do(req)
	if err != nil {
		return haystack.EmptyGrid(), err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return haystack.EmptyGrid(), NewHTTPError(resp.StatusCode, resp.Status)
	}
	respBody, err := stdio.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return haystack.EmptyGrid(), err
	}

	var reader io.ZincReader
	reader.InitString(string(respBody))
	val, err := reader.ReadVal()
	if err != nil {
		return haystack.EmptyGrid(), err
	}
	switch val := val.(type) {
	case haystack.Grid:
		if val.Meta().Get("err") != haystack.NewNull() {
			return haystack.EmptyGrid(), NewCallError(val)
		}
		return val, nil
	default:
		return haystack.EmptyGrid(), errors.New("result was not a grid")
	}
}

// post executes the given operation. The request grid is posted to the client URI and the response is parsed as a grid.
func (client *Client) get(ctx context.Context, op string, params map[string]haystack.Val) (haystack.Grid, error) {
	requestURL, err := url.Parse(client.uri + op)
	if err != nil {
		return haystack.EmptyGrid(), err
	}
	query := requestURL.Query()
	for name, val := range params {
		query.Set(name, val.ToZinc())
	}
	requestURL.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, "GET", requestURL.String(), nil)
	if err != nil {
		return haystack.EmptyGrid(), err
	}
	setStandardHeaders(req, client.auth)
	resp, err := client.clientHTTP.do(req)
	if err != nil {
		return haystack.EmptyGrid(), err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return haystack.EmptyGrid(), NewHTTPError(resp.StatusCode, resp.Status)
	}
	respBody, err := stdio.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return haystack.EmptyGrid(), err
	}

	var reader io.ZincReader
	reader.InitString(string(respBody))
	val, err := reader.ReadVal()
	if err != nil {
		return haystack.EmptyGrid(), err
	}
	switch val := val.(type) {
	case haystack.Grid:
		if val.Meta().Get("err") != haystack.NewNull() {
			return haystack.EmptyGrid(), NewCallError(val)
		}
		return val, nil
	default:
		return haystack.EmptyGrid(), errors.New("result was not a grid")
	}
}

// getAuthHeader returns the `Authorization` header to use
func (client *Client) getAuthHeader(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", client.authUri(), nil)
	if err != nil {
		return "", err
	}
	reqAuth := authMsg{
		scheme: "hello",
		attrs: map[string]string{
			"username": encoding.EncodeToString([]byte(client.username)),
		},
	}
	setStandardHeaders(req, reqAuth.toString())

	resp, respErr := client.clientHTTP.do(req)
	if respErr != nil {
		return "", respErr
	}
	respWwwAuthenticate := resp.Header.Get("WWW-Authenticate")
	resp.Body.Close()
	// If we get 200, authentication is not required
	if resp.StatusCode == 200 {
		return "", nil
	}
	if resp.StatusCode != 401 {
		return "", NewHTTPError(resp.StatusCode, "`about` endpoint with HELLO scheme returned a non 401 status: "+resp.Status)
	}

	var authErr error

	// First try Haystack standard authentication scheme
	if respWwwAuthenticate != "" {
		haystackAuthHeader, haystackErr := client.haystackAuth(ctx, respWwwAuthenticate)
		if haystackErr == nil {
			return haystackAuthHeader, nil
		} else {
			authErr = haystackErr
		}
	}

	// If we can't authenticate with Haystack, try basic auth
	basicAuthHeader, basicErr := client.basicAuthenticator().authorizationHeader(ctx)
	if basicErr == nil {
		return basicAuthHeader, nil
	} else {
		authErr = basicErr
	}

	if authErr == nil {
		authErr = NewAuthError("No suitable auth scheme found")
	}
	return "", authErr
}

func (client *Client) haystackAuth(ctx context.Context, wwwAuthenticate string) (string, error) {
	helloAuth := authMsgFromString(wwwAuthenticate)

	var authHeader string
	var authErr error
	switch strings.ToUpper(helloAuth.scheme) {
	case "SCRAM":
		authHeader, authErr = client.scramAuthenticator(helloAuth).authorizationHeader(ctx)
	case "PLAINTEXT":
		authHeader, authErr = client.plaintextAuthenticator().authorizationHeader(ctx)
	default:
		return "", NewAuthError("Auth scheme not supported: " + helloAuth.scheme)
	}
	if authErr != nil {
		return "", authErr
	}
	return authHeader, nil
}

func (client *Client) scramAuthenticator(initialMsg authMsg) scramAuthenticator {
	return scramAuthenticator{
		clientHTTP: client.clientHTTP,
		uri:        client.authUri(),
		username:   client.username,
		password:   client.password,
		initialMsg: initialMsg,
	}
}

func (client *Client) plaintextAuthenticator() plaintextAuthenticator {
	return plaintextAuthenticator{
		clientHTTP: client.clientHTTP,
		uri:        client.authUri(),
		username:   client.username,
		password:   client.password,
	}
}

func (client *Client) basicAuthenticator() basicAuthenticator {
	return basicAuthenticator{
		clientHTTP: client.clientHTTP,
		uri:        client.authUri(),
		username:   client.username,
		password:   client.password,
	}
}

// Returns the URL used to authenticate the client
func (client *Client) authUri() string {
	return client.uri + "about"
}

// filterGrid creates a Grid consisting of a `filter` Str and `limit` Number columns.
// If a value of 0 or less is passed to limit, no limit is applied.
func filterGrid(filter string, limit int) haystack.Grid {
	var limitVal haystack.Val
	if limit <= 0 {
		limitVal = haystack.NewNull()
	} else {
		limitVal = haystack.NewNumber(float64(limit), "")
	}
	gb := haystack.NewGridBuilder()
	gb.AddColNoMeta("filter")
	gb.AddColNoMeta("limit")
	gb.AddRow([]haystack.Val{
		haystack.NewStr(filter),
		limitVal,
	})
	return gb.ToGrid()
}

// filterGrid creates a Grid consisting of a `filter` Str and `limit` Number columns.
// If a value of 0 or less is passed to limit, no limit is applied.
func filterParams(filter string, limit int) map[string]haystack.Val {
	var limitVal haystack.Val
	if limit <= 0 {
		limitVal = haystack.NewNull()
	} else {
		limitVal = haystack.NewNumber(float64(limit), "")
	}
	return map[string]haystack.Val{
		"filter": haystack.NewStr(filter),
		"limit":  limitVal,
	}
}

func setStandardHeaders(req *http.Request, auth string) {
	req.Header.Add("Authorization", auth)
	req.Header.Add("User-Agent", userAgent)
	req.Header.Add("Content-Type", "text/zinc; charset=utf-8")
	req.Header.Add("Accept", "text/zinc")
}
