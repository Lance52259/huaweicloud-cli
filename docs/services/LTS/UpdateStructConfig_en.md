# UpdateStructConfig

This interface is used to modify structured configuration through a structured template.

- Service: LTS (LTS)
- API Version: v2
- Request: `PUT /v3/{{project_id}}/lts/struct/template`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_group_id
    required    string    body    Log group ID. For details, see Obtaining Account IDs, Project IDs, Log Group IDs, and Log Stream IDs.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --log_stream_id
    required    string    body    Log stream ID. For details, see Obtaining the Account ID, Project ID, Log Group ID, and Log Stream ID.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --template_id
    required    string    body    ID of the template used. When a system template is used, the current attribute can be empty.
  --template_name
    required    string    body    Indicates the name of the template used. The template name and ID are verified.
  --template_type
    required    string    body    Specifies the template type. The template type can be built-in or custom, which corresponds to the system template and user-defined template. The system template can be CTS, VPC, and ELB.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS UpdateStructConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS UpdateStructConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "log_group_id": "a520d104-1d05-493f-8ab1-edd01db848f0",
    "log_stream_id": "11061260-96cf-4dab-a7a3-ea0d7944b55b",
    "template_id": "3927291c-6fef-4fa6-9515-xxxxxxxxxxxx",
    "template_name": "value",
    "template_type": "custom"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS UpdateStructConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
""
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.2014",
  "error_msg": "Failed to create struct config."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.2016",
  "error_msg": "Failed to update struct config"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
