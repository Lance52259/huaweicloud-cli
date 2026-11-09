# CreateOneDashboard

This API is used to create or copy a dashboard.

- Service: CES (CES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/dashboards`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dashboard_id
    optional    string    body    **Definition**
    Dashboard ID.
    **Constraints**
    N/A
    **Range**
    The value must start with **db** and is followed by 22 characters of letters, digits, or a combination of both. The total length is 24 characters.
    **Default Value**
    N/A
  --dashboard_name
    optional    string    body    **Definition**
    Custom dashboard name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters and can contain only letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --enterprise_id
    optional    string    body    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    The value allows 36 characters. It can only contain lowercase letters, digits, hyphens (-), and underscores (_). You can customize an enterprise project ID. It can also be **0** (default enterprise project ID).
    **Default Value**
    N/A
  --row_widget_num
    optional    integer    body    **Definition**
    How graphs are displayed.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **0**: custom coordinates.
    - **1**: one graph per row.
    - **2**: two graphs per row.
    - **3**: three graphs per row.
    - **4**: four graphs per row.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES CreateOneDashboard/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES CreateOneDashboard/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dashboard_id": "db16564943172807wjOmoLy2",
    "dashboard_name": "Huawei Cloud full-screen monitoring dashboard.",
    "enterprise_id": "xxxxx-aaa",
    "row_widget_num": 3
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES CreateOneDashboard/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  dashboard_id
    string    **Definition**
    Dashboard ID.
    **Range**
    The value must start with **db** and is followed by 22 characters of letters, digits, or a combination of both. The total length is 24 characters.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "dashboard_id": "dbxxxxxxxxx"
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
