# ShowAssetTempAuthority

When a client requests for creating a media file greater than 20 MB, the media file needs to be uploaded to OBS by part. The client needs to obtain the authorization using this API each time before uploading a file part to OBS.

Obtains temporarily authorized URLs of APIs for [Initializing a Multipart Task](https://support.huaweicloud.com/en-us/api-obs/obs_04_0098.html), [Multipart Upload](https://support.huaweicloud.com/en-us/api-obs/obs_04_0099.html), [Merging Parts into a Complete Object](https://support.huaweicloud.com/en-us/api-obs/obs_04_0102.html), [Listing Uploaded Parts of an Object](https://support.huaweicloud.com/en-us/api-obs/obs_04_0101.html), and [Canceling a Multipart Upload Task](https://support.huaweicloud.com/en-us/api-obs/obs_04_0103.html). You need to configure the HTTP request method, header, and body according to the OBS API reference, and then request for the desired temporarily authorized URL.

The multipart upload method is the same as that in the OBS API reference, including the HTTP request method, request header, and request body. This API is used to generate a URL with authentication information (query_str) to replace the URL in the OBS API, so that the user has the temporary permission for uploading files to the bucket of VOD.

When calling the API for obtaining authorization, input bucket, object_key, and http_verb. bucket and object_key are obtained from the target field in the response body returned by the API for [Uploading Media Files to VOD](https://support.huaweicloud.com/en-us/api-vod/vod_04_0196.html). http_verb varies depending on the specified operation. This API is of v1.1 and does not support front-end cross-origin access, but supports back-end access. If front-end cross-origin access is required, use the API of v1.0. For details, see [Obtaining Authorization for Multipart Upload](vod_04_0009.xml). The response by the API of v1.1 does not require combining the URL. Obtain **sign_str** in the response and then send the request.

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/asset/authority`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --bucket
    required    string    query    Bucket name
    
    Value of bucket obtained in the target field in the response body returned by the API for [Uploading Media Files to VOD](https://support.huaweicloud.com/en-us/api-vod/vod_04_0196.html).
  --http_verb
    required    string    query    HTTP method for calling the OBS API for multipart upload. For details about the suitable HTTP method, see the OBS API reference.
    
    - Initializing an upload task: POST
    - Uploading a part: PUT
    - Merging parts: POST
    - Canceling a part: DELETE
    - Listing uploaded parts: GET
  --object_key
    required    string    query    Object name
    
    Value of object obtained in the target field in the response body returned by the API for [Uploading Media Files to VOD](https://support.huaweicloud.com/en-us/api-vod/vod_04_0196.html).
  --content_md5
    optional    string    query    MD5 value of each uploaded part
  --content_type
    optional    string    query    content-type of a file type. For example, MP4 corresponds to video/mp4.
  --part_number
    optional    integer    query    ID of each uploaded part
    
    Value range: [1,10000]
  --upload_id
    optional    string    query    ID of an upload task, which is returned by OBS after initialization
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ShowAssetTempAuthority --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ShowAssetTempAuthority --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "bucket": "value",
    "content_md5": "value",
    "content_type": "value",
    "http_verb": "value",
    "object_key": "value",
    "part_number": 1,
    "upload_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ShowAssetTempAuthority --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sign_str
    string    Signed URL. For details about the API calling example, see [Example 2: Uploading a Media File More Than 20 MB by Part](https://support.huaweicloud.com/en-us/api-vod/vod_04_0216.html).
    
    Example: https://{obs_domain}/{bucket}?AWSAccessKeyId={AccessKeyID}&Expires={ExpiresValue}&Signature={Signature}
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sign_str": "https://obs.cn-north-4.myhuaweicloud.com:443/obs-vod-1/%7Bproject_id%7D/f488337c31c8e4622f1590735b134c65/Avatar_480P.mp4?AWSAccessKeyId=CBN2JOVSQVVUREU0RCSN\u0026Expires=1518147618\u0026Signature=kZYh0hEos2VJhjjdHC2zVAHGyXA%3D"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
