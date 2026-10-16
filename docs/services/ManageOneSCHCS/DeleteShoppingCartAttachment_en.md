# DeleteShoppingCartAttachment

Delete information about a specific attachment.
The sample for curl: 
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXX" -H 'Content-Type:application/json;charset=utf8' -X DELETE  https://accessip:port/rest/shoppingcart/v3.0/attachments/xxxx
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `DELETE /rest/shoppingcart/v3.0/attachments/{{attachment_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --attachment_id
    required    string    path    Indicates the ID of the attachment to be deleted,the ID returned after uploading the attachment
```

## Examples

```bash
hcloud ManageOneSCHCS DeleteShoppingCartAttachment --cli-profile=profileName --attachment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
