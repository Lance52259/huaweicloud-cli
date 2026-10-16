# ListDevServerJobTemplates

This API is used to obtain the list of available Lite Server job templates. It is used when you need to view available job templates and select a proper template to create a Lite Server task. After the query, the API returns all available Lite Server job templates, including the template ID, name, and description. If no template is available in the system, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/jobs/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    optional    string    query    **Definition**: ID of the DevServer job template.
    **Constraints**: The value can contain 1 to 64 characters. Letters, digits, and hyphens (-) are allowed.
    **Range**: N/A
    **Default Value**: N/A
  --name
    optional    string    query    **Definition**: Name of the DevServer job template.
    **Constraints**: The value can contain letters, digits, and hyphens (-).
    **Range**: N/A
    **Default Value**: N/A
  --type
    optional    string    query    **Definition**: Type of the DevServer job template.
    **Constraints**: The value can contain letters, digits, and hyphens (-).
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ListDevServerJobTemplates --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  current
    integer    Current page number.
  data.[N].id
    string    Task template ID.
  data.[N].name
    string    Task template name.
  data.[N].description
    string    Task template description.
  data.[N].type
    string    **Definition**: Task template type.
    **Range**: **COMMON**, **LOG_COLLECT**, and others.
  data.[N].flavor_type
    string    **Definition**: Flavor type.
    **Range**: **ASCEND_SNT9B**, **ASCEND_SNT9C**, and **ASCEND_GENERIC**.
  data.[N].params.[N].name
    string    Name.
  data.[N].params.[N].description
    string    Description.
  data.[N].params.[N].value
    string    Value.
  data.[N].params.[N].visible
    string    **Definition**: Specifies whether to display on the console.
    **Range**: **true** or **false**.
  data.[N].params.[N].regex
    string    Regular expression verification.
  pages
    integer    Total number of pages.
  size
    integer    Number of records on each page.
  total
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": 0,
  "data": [
    {
      "flavor_type": "ASCEND_GENERIC",
      "id": "2b087a09-e90d-414c-9b15-ffec45e400e9",
      "params": [
        {
          "description": "Configure the RoCE network uplink ports properly and set up the parameter plane network with correct IP addresses, subnet masks, and gateways.",
          "name": "JOB_ITEM_RDMA_CONFIG",
          "regex": "^[A-Za-z0-9-_]{1,128}$",
          "value": "Parameter Plane Network Configuration",
          "visible": "true"
        },
        {
          "description": "Detect and fix security vulnerabilities in the HCE2.0 system.",
          "name": "JOB_ITEM_SYSTEM_FIX",
          "regex": "^[A-Za-z0-9-_]{1,128}$",
          "value": "System Bug Fixes",
          "visible": "true"
        },
        {
          "description": "Timeout of RDMA_CONFIG job item",
          "name": "TIMEOUT_RDMA_CONFIG",
          "regex": "^[A-Za-z0-9-_]{1,128}$",
          "value": "300",
          "visible": "false"
        },
        {
          "description": "Timeout of SYSTEM_FIX job item",
          "name": "TIMEOUT_SYSTEM_FIX",
          "regex": "^[A-Za-z0-9-_]{1,128}$",
          "value": "300",
          "visible": "false"
        }
      ],
      "type": "ASCEND_SYSTEM_CONFIG"
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
