# ShowCollectorChannel

This API is used to display collection channels.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/channels/{{channel_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --channel_id
    required    string    path    Collection channel ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowCollectorChannel/v1 --cli-profile=profileName --project_id=value --channel_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_by
    string    IAM user ID.
  description
    string    Description.
  error
    string    **Definition**
    Collection channel failure type.
    - **SUCCESS**: successful
    - **FILE_UPLOAD_ERROR**: The file upload failed.
    - **FILE_COPY_ERROR**: The file copy failed.
    - **FILE_ZIP_ERROR**: The file compression failed.
    - **SALT_EXECUTE_ERROR**: The Salt execution failed.
    
    **Constraints**
    N/A
    **Range**
    - **SUCCESS**
    - **FILE_UPLOAD_ERROR**
    - **FILE_COPY_ERROR**
    - **FILE_ZIP_ERROR**
    - **SALT_EXECUTE_ERROR**
    
    **Default Value**
    N/A
  group_id
    string    UUID
  input.[N]
    array<string>    Description.
  nodes.[N].args.[N].key
    string    Key.
  nodes.[N].args.[N].value
    string    Value.
  nodes.[N].node_id
    string    UUID
  nodes.[N].node_status
    string    **Definition**
    Node status.
    - **RUN**: running
    - **STOP**: stopped
    
    **Constraints**
    N/A
    **Range**
    - **RUN**
    - **STOP**
    
    **Default Value**
    N/A
  operation_status
    string    **Definition**
    Deployment progress of the collection channel.
    - **READY**: pending deployment
    - **START**: deployment started
    - **SUCCESS**: deployment succeeded
    - **FAIL**: deployment failed
    
    **Constraints**
    N/A
    **Range**
    - **READY**
    - **START**
    - **SUCCESS**
    - **FAIL**
    
    **Default Value**
    N/A
  output.[N]
    array<string>    Description.
  parser_id
    string    UUID
  parser_name
    string    Tenant name.
  title
    string    Related title.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_by": "0997a2e55700f3171ffdc014a8249457",
  "description": "",
  "group_id": "94e44a23-2673-4779-9517-f3b1ee451e7c",
  "input": [
    {
      "children": [],
      "connection_module_id": "8e70986f-9a4f-4aef-a693-ec50747a8bf4",
      "fields": [
        {
          "name": "mode",
          "other": "null",
          "template_field_id": "926867ed-e31f-4766-911b-bad57f0c436a",
          "type": "string",
          "value": "server"
        },
        {
          "name": "port",
          "other": "null",
          "template_field_id": "a784d1d7-e049-4602-a7a8-c8cc1bff8c65",
          "type": "number",
          "value": "6666"
        },
        {
          "name": "codec",
          "other": "null",
          "template_field_id": "4d839ce2-485c-4a93-b778-fd02b6ad308e",
          "type": "string",
          "value": "json"
        },
        {
          "name": "type",
          "other": "null",
          "template_field_id": "774ce36f-6a46-4114-9d9f-6fba83590fd7",
          "type": "string",
          "value": "tcp"
        }
      ],
      "module_id": "d50a6f78-53f3-4814-8e34-7cb80ecb98fe",
      "name": "tcp",
      "template_id": "d51164ad-40a4-4b26-9b9d-d454da34adec"
    }
  ],
  "nodes": [
    {
      "args": [
        {
          "key": "#service_url",
          "value": "192.168.0.49"
        }
      ],
      "node_id": "95cf3f44fd144595b84c5957fde4d739",
      "node_status": "RUN"
    }
  ],
  "operation_status": "SUCCESS",
  "output": [
    {
      "children": [],
      "connection_module_id": "2dcaadc1-83a1-442f-bbd2-7e88d0b05c69",
      "fields": [
        {
          "name": "type",
          "other": "null",
          "template_field_id": "8a767f76-9009-4197-8b34-341c81eaca44",
          "type": "string",
          "value": "tenant"
        },
        {
          "name": "pipeId",
          "other": "fa4dad11-ed76-4fff-911d-7bedfe80ce03",
          "template_field_id": "8a767f76-9009-4197-8b44-341c80eaca44",
          "type": "string",
          "value": "fa4dad11-ed76-4fff-911d-7bedfe80ce03"
        },
        {
          "name": "domain_name",
          "other": "null",
          "template_field_id": "2d5dfaed-c9d5-4e9b-b7a6-244001c3b3ee",
          "type": "string",
          "value": "hwstaff_p_SecCMCC"
        },
        {
          "name": "user_name",
          "other": "null",
          "template_field_id": "35c79e3b-595c-4328-927d-e181d9367393",
          "type": "string",
          "value": "deploy"
        },
        {
          "name": "user_password",
          "other": "null",
          "template_field_id": "35c79e3b-595c-4328-927d-e181d9367394",
          "type": "string",
          "value": ""
        }
      ],
      "module_id": "a5dde5f3-da13-4f1c-9b5b-f05df89517ff",
      "name": "pulsar",
      "template_id": "c4618e27-5c9c-45fc-9a70-e5c5a7ce49d8"
    }
  ],
  "parser_id": "a009aa99-3521-4ec0-8827-811e277515b1",
  "parser_name": "quick",
  "title": "honneypot-channel"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
