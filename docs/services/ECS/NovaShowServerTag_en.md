# NovaShowServerTag

This API is used to query whether an ECS has a specified tag.

You are required to use the HTTP header X-OpenStack-Nova-API-Version: 2.26 to specify the microversion on the client.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/servers/{{server_id}}/tags/{{tag}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --server_id
    required    string    path    Specifies the ECS ID.
  --tag
    required    string    path    Specifies the key of the tag to be queried. If no key is specified, all tags of the ECS will be displayed.
    
     > NOTE：
    
     - Tag functions have been upgraded on the public cloud. If the tags added before the function upgrade are in the format of "Key.Value", query tags using "Key".
    
     - For example, an existing tag is "a.b". The tag can be queried in the format of "tag=a.b" before and in the format of "tag=a" now according to the new tag rules.
```

## Examples

```bash
hcloud ECS NovaShowServerTag --cli-profile=profileName --project_id=value --server_id=value --tag=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
