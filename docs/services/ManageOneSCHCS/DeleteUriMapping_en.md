# DeleteUriMapping

Delete an URI mapping

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X DELETE "https://{endpoint}/silvan/rest/v1.0/uri-mapping/e5c9831cd3294eeda5ba3dd1a0460921"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `DELETE /silvan/rest/v1.0/uri-mapping/{{uri_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English). The default value is en-us.
  --uri_id
    required    string    path    ID of a URI mapping, the value contains a maximum of 36 characters.
```

## Examples

```bash
hcloud ManageOneSCHCS DeleteUriMapping --cli-profile=profileName --uri_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
