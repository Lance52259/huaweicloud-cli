# ListObsBucketObjects

Querying the Object List in an OBS Bucket

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `GET /v2/rtc-ops/buckets/objects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --bucket
    required    string    query    Specifies the name of the bucket to be queried.
  --location
    required    string    query    Querying the Region Where a Bucket Is Located
  --type
    required    string    query    Folders or objects. The former is the query directory, and the latter is the query object.
  --prefix
    optional    string    query    Prefix of object name, which can be regarded as the folder path.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC ListObsBucketObjects/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListObsBucketObjects/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "bucket": "value",
    "location": "value",
    "prefix": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudRTC ListObsBucketObjects/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of objects.
  objects.[N].file_name
    string    Object name.
  objects.[N].size
    integer    File size, in unit of KB.
  objects.[N].last_modified
    string    Last modification time, for example, 2020/07/16 15:11:55 GMT+08:00.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
