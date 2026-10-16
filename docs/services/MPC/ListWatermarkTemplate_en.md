# ListWatermarkTemplate

This API is used to query one or more custom watermark templates by template ID or page number.


- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/template/watermark`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --page
    optional    integer    query    Page number. If **task_id** is specified, this parameter is invalid.
    
     Default value: **0**.
  --size
    optional    integer    query    Number of records on each page. If **template_id** is specified, this parameter is invalid. The value ranges from 1 to 100.
  --template_id
    optional    array<integer>    query    Watermark template ID. A maximum of 10 template IDs can be queried at a time.
```

## Examples

1. Run `hcloud MPC ListWatermarkTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListWatermarkTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "page": 1,
    "size": 1,
    "template_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud MPC ListWatermarkTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of queried watermark templates
  templates.[N]
    array<string>    Details about queried watermark templates
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "templates": [
    {
      "base": "input",
      "dx": 0.1,
      "dy": 0.1,
      "height": 0.1,
      "image_process": "Original",
      "referpos": "TopRight",
      "template_id": 2743,
      "template_name": "createWatermarkTemplate1xYcdyUz",
      "timeline_duration": "ToEND",
      "timeline_start": 0,
      "type": "Image",
      "width": 0.1
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "MPC.10202",
  "error_msg": "Invalid request parameter."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
