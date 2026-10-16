# ListCollectorModuleTemplate

This API is used to list parsers.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/module-templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --parser_type
    optional    string    query    **Definition**
    Parsing type.
    - **FILTER**: filtering
    - **INPUT**: input
    - **OUTPUT**: output
    
    **Constraints**
    N/A
    **Range**
    - **FILTER**
    - **INPUT**
    - **OUTPUT**
    
    **Default Value**
    N/A
```

## Examples

```bash
hcloud SecMaster ListCollectorModuleTemplate/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  common.[N].description
    string    Description.
  common.[N].name
    string    Template name.
  common.[N].template_id
    string    UUID
  common.[N].title
    string    Name.
  list.[N].description
    string    Description.
  list.[N].name
    string    Template name.
  list.[N].template_id
    string    UUID
  list.[N].title
    string    Name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "common": [],
  "list": [
    {
      "description": "TCP",
      "name": "tcp",
      "template_id": "d51164ad-40a4-4b26-9b9d-d454da34adec",
      "title": "Tcp input"
    },
    {
      "description": "UDP",
      "name": "udp",
      "template_id": "f3f6b4d7-4109-4a0c-aa1e-d07b061c1f14",
      "title": "UDP input"
    },
    {
      "description": "OBS",
      "name": "s3",
      "template_id": "f803edfa-b3b7-4755-843c-91244c8a821b",
      "title": "Obs input"
    },
    {
      "description": "Kafka",
      "name": "kafka",
      "template_id": "a65edef3-2979-42cf-b275-ea53ce89168f",
      "title": "Kafka input"
    },
    {
      "description": "SecMaster",
      "name": "pulsar",
      "template_id": "f7a38175-378c-479e-94aa-2e3ddc416111",
      "title": "Pipe input"
    },
    {
      "description": "Elasticsearch",
      "name": "elasticsearch",
      "template_id": "e56f8c4b-f967-de54-3aae-ca347aa46848",
      "title": "CSS input"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
