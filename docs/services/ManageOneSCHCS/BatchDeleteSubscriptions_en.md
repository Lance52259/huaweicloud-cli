# BatchDeleteSubscriptions

Delete products in the shopping cart.You can delete products one by one or in batches, as well as clear the shopping cart. If the list contains only one value which is all or ALL, the shopping cart is cleared. If the list contains only one value which is not all or ALL, one product is deleted. If the list contains multiple values each of which is not all or ALL, multiple products are deleted.
The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxxx" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{"ids:["20200321133319663519945"]}' https://accessip:port/rest/shoppingcart/v3.0/subscriptions/delete
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/shoppingcart/v3.0/subscriptions/delete`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --ids.[N]
    optional    array<string>    body    Indicates the order ID list of the shopping cart.
```

## Examples

1. Run `hcloud ManageOneSCHCS BatchDeleteSubscriptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS BatchDeleteSubscriptions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ids": [
      {}
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS BatchDeleteSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
