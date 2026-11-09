# ListConfs

This API is used to query the configuration file list.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/lgsconf/listconfs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to query.
  --limit
    optional    string    query    Number of displayed items on each page, the default value is 10.
  --offset
    optional    string    query    The start value of the query, default value is 1.
```

## Examples

```bash
hcloud CSS ListConfs/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  confs.[N].name
    string    -
  confs.[N].status
    string    -
  confs.[N].confContent
    string    -
  confs.[N].setting.workers
    integer    -
  confs.[N].setting.batchSize
    integer    -
  confs.[N].setting.batchDelayMs
    integer    -
  confs.[N].setting.queueType
    string    -
  confs.[N].setting.queueCheckPointWrites
    integer    -
  confs.[N].setting.queueMaxBytesMb
    integer    -
  confs.[N].updateAt
    string    -
  confs.[N].desc
    string    -
  confs.[N].sensitiveWordsShielding
    boolean    -
  totalSize
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "confs": [
    {
      "confContent": "xxxxxxxx",
      "name": "conf1",
      "setting": {
        "batchDelayMs": 50,
        "batchSize": 125,
        "queueCheckPointWrites": 1024,
        "queueMaxBytesMb": 1024,
        "queueType": "persisted",
        "workers": 2
      },
      "status": "available",
      "updateAt": "2021-09-29T02:44:44"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
