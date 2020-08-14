package util

import (
    "crypto/hmac"
    "crypto/sha1"
    "encoding/base64"
    "fmt"
    "github.com/huaweicloud/huaweicloud-sdk-go/auth/aksk"
    "net/http"
    "net/url"
    "sort"
    "strings"
    "time"
)

const (
    OBS_AUTH_PREFIX        = "OBS"
    HEADER_DATE            = "Date"
    HEADER_DATE_LOWWER     = "date"
    HEADER_DATE_OBS        = "x-obs-date"
    HEADER_HOST            = "Host"
    HEADER_CONTENT_MD5     = "Content-MD5"
    HEADER_CONTENT_LENGTH  = "Content-Length"
    HEADER_AUTH            = "Authorization"
    HEADER_PREFIX_OBS      = "x-obs-"
    HEADER_PREFIX_META_OBS = "x-obs-meta-"
    HEADER_STS_TOKEN_OBS   = "x-obs-security-token"
)

var obsNecessaryHeader = []string{"content-md5", "content-type", "date"}

// AK/SK mode
func GetCredentialAKSK(request *http.Request, AccessKey string, SecretKey string) error {

    if len(AccessKey) == 0 || len(SecretKey) == 0 {
        return fmt.Errorf("invalid AK/SK, check your profile")
    }

    signOption := aksk.SignOptions{
        AccessKey: AccessKey,
        SecretKey: SecretKey,
    }

    aksk.Sign(request, signOption)

    return nil
}

func FormatUtcToRfc1123(t time.Time) string {
    ret := t.UTC().Format(time.RFC1123)
    return ret[:strings.LastIndex(ret, "UTC")] + "GMT"
}

func HmacSha1(key, value []byte) []byte {
    mac := hmac.New(sha1.New, key)
    _, err := mac.Write(value)
    if err != nil {
        fmt.Println(err)
    }
    return mac.Sum(nil)
}

func getBucketName(host string) (bucketName string) {

    // https://XXX
    hostSlice := strings.Split(host[8:], Separator)
    if hostSlice[0] != "obs" {
        bucketName = hostSlice[0]
    }

    return
}

func getCanonicalizeResource(URL *url.URL) (canonicalizeUrl string) {

    if IsSelfDefHost(URL.Host) {
        // self defined host
        canonicalizeUrl = "/" + URL.Host + "/"
    } else {
        bucketName := getBucketName(URL.String())
        if len(bucketName) == 0 {
            canonicalizeUrl = "/"
        } else {
            canonicalizeUrl = "/" + bucketName + "/"
        }
    }

    // no object
    if len(URL.Path) <= 1 {
        return
    }

    object := URL.Path[1:]
    canonicalizeUrl += object

    // no subject
    if len(URL.RawQuery) == 0 {
        return
    }

    canonicalizeUrl += "?" + URL.RawQuery

    return
}

func getSignHeader(header map[string][]string) (map[string][]string, []string) {

    length := len(header)
    tempHeader := make(map[string][]string, length)
    signMembers := make([]string, 0, length)

    // get sign header member
    for signMember, value := range header {
        _signMember := strings.ToLower(strings.TrimSpace(signMember))

        // header members below need to sign
        if _signMember == "content-md5" || _signMember == "content-type" ||
            _signMember == "date" || strings.HasPrefix(_signMember, HEADER_PREFIX_OBS) {

            signMembers = append(signMembers, _signMember)
            tempHeader[_signMember] = value
        }
    }

    // set necessary sign member if not exist
    // "content-md5", "content-type", "date"
    for _, necessaryHeader := range obsNecessaryHeader {
        if _, ok := tempHeader[necessaryHeader]; !ok {
            tempHeader[necessaryHeader] = []string{""}
            signMembers = append(signMembers, necessaryHeader)
        }
    }

    // if x-obs-date exist, set date empty
    if _, ok := tempHeader[HEADER_DATE_LOWWER]; ok {
        if _, ok := tempHeader[HEADER_DATE_OBS]; ok {
            tempHeader[HEADER_DATE_LOWWER] = []string{""}
        }
    }

    sort.Strings(signMembers)

    return tempHeader, signMembers
}

func getObsHeader(tempHeader map[string][]string, signMember string) (value string) {

    if !strings.HasPrefix(signMember, HEADER_PREFIX_OBS) {
        // Date、Content-Type、Content-MD5
        value = strings.Join(tempHeader[signMember], ",")
        return
    }

    if strings.HasPrefix(signMember, HEADER_PREFIX_META_OBS) {
        // x-obj-meta-XXX
        for index, v := range tempHeader[signMember] {
            value += strings.TrimSpace(v)
            if index != len(tempHeader[signMember])-1 {
                value += ","
            }
        }
    } else {
        // x-obj-XXX
        value = strings.Join(tempHeader[signMember], ",")
    }

    value = fmt.Sprintf("%s:%s", signMember, value)

    return value
}

func getCanonicalizeHeader(header map[string][]string) string {

    tempHeader, signMembers := getSignHeader(header)

    // construct CanonicalizeHeader
    CanonicalizeHeader := make([]string, 0, len(signMembers))
    for _, signMember := range signMembers {

        value := getObsHeader(tempHeader, signMember)
        CanonicalizeHeader = append(CanonicalizeHeader, value)
    }

    return strings.Join(CanonicalizeHeader, NewlineSeparator)
}

func getStringToSign(method, canonicalizeHeader, canonicalizeUrl string) string {

    return strings.Join([]string{method, NewlineSeparator, canonicalizeHeader, NewlineSeparator, canonicalizeUrl}, "")
}

func doSignature(secretKey, method, canonicalizeHeader, canonicalizedUrl string) string {

    stringToSign := getStringToSign(method, canonicalizeHeader, canonicalizedUrl)
    return Base64Encode(HmacSha1([]byte(secretKey), []byte(stringToSign)))
}

// OBS AK/SK mode
func GetCredentialOBSAKSK(request *http.Request, accessKey, secretKey, stsTToken string) error {

    if len(accessKey) == 0 || len(secretKey) == 0 {
        return fmt.Errorf("invalid AK/SK, check your profile")
    }

    Date := FormatUtcToRfc1123(time.Now().UTC())
    request.Header.Add(HEADER_DATE, Date)
    request.Header.Add(HEADER_HOST, request.Host)
    if len(stsTToken) > 0 {
        // temp ak/sk + securityToken auth
        request.Header.Add(HEADER_STS_TOKEN_OBS, stsTToken)
    }

    canonicalizeHeader := getCanonicalizeHeader(request.Header)
    CanonicalizeResource := getCanonicalizeResource(request.URL)

    Signature := doSignature(secretKey, request.Method, canonicalizeHeader, CanonicalizeResource)
    authorization := fmt.Sprintf("%s %s:%s", OBS_AUTH_PREFIX, accessKey, Signature)
    request.Header.Add(HEADER_AUTH, authorization)

    return nil
}

func Base64Encode(input []byte) string {
    return base64.StdEncoding.EncodeToString(input)
}

func Base64Decode(input string) []byte {
    output, err := base64.StdEncoding.DecodeString(input)
    if err != nil {
        fmt.Println(err)
    }

    return output
}