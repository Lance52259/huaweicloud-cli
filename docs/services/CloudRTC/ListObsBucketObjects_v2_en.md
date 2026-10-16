# ListObsBucketObjects

Querying the Object List in an OBS Bucket

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `GET /v2/rtc-ops/buckets/objects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CloudRTC ListObsBucketObjects/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListObsBucketObjects/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CloudRTC ListObsBucketObjects/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
