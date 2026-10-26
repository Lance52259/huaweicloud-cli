# DeleteNotificationTemplate

This interface is used to delete a notification template.

- Service: LTS (LTS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/{{domain_id}}/lts/events/notification/templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    path    Account ID. For details, see Obtaining Account IDs, Project IDs, Log Group IDs, and Log Stream IDs.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --template_names.[N]
    required    array<string>    body    Name array of the template to be deleted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS DeleteNotificationTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS DeleteNotificationTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "template_names": [
      {}
    ]
  },
  "path": {
    "domain_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS DeleteNotificationTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.2015",
  "error_msg": "delete template name is empty or projectId is null"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.2015",
  "error_msg": "Failed to delete notification template."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
