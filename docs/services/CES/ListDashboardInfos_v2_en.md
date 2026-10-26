# ListDashboardInfos

This API is used to query dashboards.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/dashboards`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dashboard_id
    optional    string    query    **Definition**
    Dashboard ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **db** and is followed by 22 characters of letters, digits, or a combination of both. The total length is 24 characters.
    **Default Value**
    N/A
  --dashboard_name
    optional    string    query    **Definition**
    Dashboard name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters and can only contain letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --dashboard_type
    optional    string    query    **Definition**
    Dashboard type.
    **Constraints**
    N/A
    **Range**
    - **monitor_dashboard**: dashboard
    - **other**: custom dashboard
    **Default Value**
    N/A
  --enterprise_id
    optional    string    query    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    The value allows 36 characters. It can only contain lowercase letters, digits, hyphens (-), and underscores (_). You can customize an enterprise project ID. The value can also be **0** (default enterprise project ID) or **all_granted_eps** (all enterprise project IDs).
    **Default Value**
    N/A
  --is_favorite
    optional    boolean    query    **Definition**
    Whether a dashboard in an enterprise project is added to favorites.
    **Constraints**
    If this parameter is specified, **enterprise_id** is mandatory.
    **Range**
    - **true**: added to favorites
    - **false**: not added to favorites
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListDashboardInfos/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListDashboardInfos/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dashboard_id": "value",
    "dashboard_name": "value",
    "dashboard_type": "value",
    "enterprise_id": "value",
    "is_favorite": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListDashboardInfos/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dashboards.[N]
    array<string>    **Definition**
    Dashboard list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dashboards": [
    {
      "create_time": 1111111111111,
      "creator_name": "creator_name",
      "dashboard_id": "dbxxxxxxxxxxxxxxxxxxxxxx",
      "dashboard_name": "dashboard_name",
      "enterprise_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "is_favorite": false,
      "row_widget_num": 3,
      "widget_num": 1
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
