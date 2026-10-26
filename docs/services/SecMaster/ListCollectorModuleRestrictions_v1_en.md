# ListCollectorModuleRestrictions

This API is used to query the list of parser rules.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/module-templates/restriction`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --template_ids.[N]
    required    array<string>    body    UUID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListCollectorModuleRestrictions/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListCollectorModuleRestrictions/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "template_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListCollectorModuleRestrictions/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].fields.[N].default_value
    string    **Default Value**
  [N].fields.[N].description
    string    Description.
  [N].fields.[N].example
    string    Example.
  [N].fields.[N].name
    string    Rule name.
  [N].fields.[N].required
    boolean    Mandatory or not.
  [N].fields.[N].restrictions.[N].logic
    boolean    Logical condition.
  [N].fields.[N].restrictions.[N].title
    string    Related title.
  [N].fields.[N].restrictions.[N].type
    string    Rule type.
  [N].fields.[N].restrictions.[N].value
    string    Rule name.
  [N].fields.[N].template_field_id
    string    UUID
  [N].fields.[N].title
    string    Related title.
  [N].fields.[N].type
    string    Rule type.
  [N].template_id
    string    UUID
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "fields": [
      {
        "default_value": "server",
        "description": "Mode",
        "example": "mode=\u003e\"server\"",
        "name": "mode",
        "required": true,
        "restrictions": [
          {
            "logic": false,
            "title": "Server",
            "type": "option",
            "value": "server"
          }
        ],
        "template_field_id": "926867ed-e31f-4766-911b-bad57f0c436a",
        "title": "Mode",
        "type": "string"
      },
      {
        "default_value": "1025",
        "description": "Port",
        "example": "port=\u003e1025",
        "name": "port",
        "required": true,
        "restrictions": [
          {
            "logic": false,
            "title": "min",
            "type": "min",
            "value": "1025"
          },
          {
            "logic": false,
            "title": "max",
            "type": "max",
            "value": "65535"
          }
        ],
        "template_field_id": "a784d1d7-e049-4602-a7a8-c8cc1bff8c65",
        "title": "Port",
        "type": "number"
      },
      {
        "default_value": "plain",
        "description": "Codec",
        "example": "codec=\u003e\"plain\"",
        "name": "codec",
        "required": true,
        "restrictions": [
          {
            "logic": false,
            "title": "Json",
            "type": "option",
            "value": "json"
          },
          {
            "logic": false,
            "title": "Plain",
            "type": "option",
            "value": "plain"
          }
        ],
        "template_field_id": "4d839ce2-485c-4a93-b778-fd02b6ad308e",
        "title": "Codec",
        "type": "string"
      },
      {
        "default_value": "tcp",
        "description": "Type",
        "example": "type=\u003e\"tcp\"",
        "name": "type",
        "required": false,
        "template_field_id": "774ce36f-6a46-4114-9d9f-6fba83590fd7",
        "title": "Type",
        "type": "string"
      },
      {
        "default_value": "null",
        "description": "Ssl_cert",
        "example": "ssl_cert=\u003e\"/opt/123.cert\"",
        "name": "ssl_cert",
        "required": false,
        "template_field_id": "c68ff654-9f36-44f9-8e26-0613c06f4839",
        "title": "Ssl_cert",
        "type": "file"
      },
      {
        "default_value": "false",
        "description": "Ssl_enable",
        "example": "ssl_enable=\u003etrue",
        "name": "ssl_enable",
        "required": false,
        "restrictions": [
          {
            "logic": false,
            "title": "False",
            "type": "option",
            "value": "false"
          },
          {
            "logic": false,
            "title": "True",
            "type": "option",
            "value": "true"
          }
        ],
        "template_field_id": "ec928aae-fdda-4261-af9c-373ec5203ab5",
        "title": "Ssl_enable",
        "type": "boolean"
      },
      {
        "default_value": "",
        "description": "Ssl_key",
        "example": "ssl_key=\u003e\"/opt/123.cert\"",
        "name": "ssl_key",
        "required": false,
        "template_field_id": "5ea8b7b5-b773-4658-8c85-2241b1a19fc6",
        "title": "Ssl_key",
        "type": "file"
      },
      {
        "default_value": "",
        "description": "Ssl_key_passphrase",
        "example": "ssl_key_passphrase=\u003e\"\"",
        "name": "ssl_key_passphrase",
        "required": false,
        "template_field_id": "359ff2a8-7fab-4206-b7ba-590dbeb55682",
        "title": "Ssl_key_passphrase",
        "type": "string"
      }
    ],
    "template_id": "d51164ad-40a4-4b26-9b9d-d454da34adec"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
