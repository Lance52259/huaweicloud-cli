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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --attachment_id
    required    string    path    Indicates the ID of the attachment to be deleted,the ID returned after uploading the attachment
```

## Examples

```bash
hcloud ManageOneSCHCS DeleteShoppingCartAttachment --cli-profile=profileName --attachment_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
