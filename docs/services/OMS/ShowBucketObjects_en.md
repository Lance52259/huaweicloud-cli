# ShowBucketObjects

This API is used to list objects in a bucket.

- Service: OMS (OMS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/objectstorage/buckets/objects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --behind_filename
    required    string    body    The name of the last object on the current page (offset).
  --bucket_name
    required    string    body    The bucket name.
  --cloud_type
    required    string    body    The cloud service provider. The value can be AWS, Aliyun, Qiniu, QingCloud, Tencent, Baidu, KingsoftCloud, Azure, UCloud, Huawei Cloud, URLSource, Google or HEC.
    The default value is Aliyun.
  --data_center
    required    string    body    The region.
  --file_path
    required    string    body    The path to be queried in the bucket, which must end with a slash (/).
  --page_size
    required    integer    body    The page size.
  --ak
    optional    string    body    The AK for accessing the source bucket.
  --app_id
    optional    string    body    Tencent Cloud AppID. This parameter is required when the source is Tencent Cloud. You can obtain the value from the account information page on the Tencent Cloud console.
  --connection_string
    optional    string    body    Connection string for Microsoft Cloud Blob authentication.
  --json_auth_file
    optional    string    body    Used for Google Cloud Storage authentication.
  --sk
    optional    string    body    The SK for accessing the source bucket.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OMS ShowBucketObjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OMS ShowBucketObjects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ak": "xxxxxak",
    "app_id": "apptest123",
    "behind_filename": "xxx",
    "bucket_name": "xxxx",
    "cloud_type": "HuaweiCloud",
    "connection_string": "string",
    "data_center": "cn-north-x",
    "file_path": "xxx/",
    "json_auth_file": "string",
    "page_size": 100,
    "sk": "xxxxxsk"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud OMS ShowBucketObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  next_page
    boolean    Whether there is a next page.
  next_marker
    string    Marker required for querying the next page (object name at the end of the current page, offset)
  records.[N].name
    string    The object name.
  records.[N].size
    string    The object size. If the object does not have the size attribute, "--" is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nextMarker": null,
  "nextpage": false,
  "records": [
    {
      "name": "xxxx",
      "size": "--"
    },
    {
      "name": "xxxx",
      "size": "73.59 MB"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
