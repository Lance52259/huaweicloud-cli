# ListRetentionHistories

Obtain image retention records.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/retentions/histories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
  --filter
    optional    string    query    limit::{limit}|offset::{offset}, {limit} is the number of records,{offset} is the start index. Note: The offset and limit parameters must be used together.
  --limit
    optional    string    query    Number of returned records. Parameters **offset** and **limit** should always be used together.
  --offset
    optional    string    query    Start index. Parameters **offset** and **limit** should always be used together.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListRetentionHistories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListRetentionHistories --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "namespace": "value",
    "repository": "value"
  },
  "query": {
    "filter": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListRetentionHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  retention_log.[N].created_at
    string    Creation time
  retention_log.[N].id
    integer    ID
  retention_log.[N].namespace
    string    Organization name
  retention_log.[N].repo
    string    Image repository name
  retention_log.[N].retention_id
    integer    Image retention policy ID
  retention_log.[N].rule_type
    string    Policy
  retention_log.[N].tag
    string    Image tag
  total
    integer    Total number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "retention_log": [
    {
      "created_at": "2020-04-17T08:01:09.658309Z",
      "id": 9088,
      "namespace": "hwstaff_l00283074",
      "repo": "experience_2048",
      "retention_id": 91,
      "rule_type": "{\"template\":\"tag_rule\",\"params\":{\"num\":\"7\"},\"tag_selectors\":[]}",
      "tag": "4"
    }
  ],
  "total": "\u00011\n"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
