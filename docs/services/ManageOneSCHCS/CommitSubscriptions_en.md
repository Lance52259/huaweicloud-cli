# CommitSubscriptions

Submmit subscriptions in the shopping cart.
The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxx" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{json}'  https://accessip:port/rest/shoppingcart/v3.0/subscriptions
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/shoppingcart/v3.0/subscriptions`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --operate_type
    required    string    body    Indicates the order type. Value apply indicates an application order.
  --project_id
    required    string    body    Indicates the resource space ID. The ID can contain a maximum of 36 characters.
  --region_id
    required    string    body    Indicates the region ID.The value can contain a maximum of 36 characters.
  --subscriptions.[N].id
    required    string    body    Indicates the item ID list of subscription.The value can contain a maximum of 36 characters.
  --attachment_key
    optional    string    body    Indicates Associated Attachments Random Code
  --comments
    optional    string    body    Indicates the remarks for the subscription.The value can contain a maximum of 1024 characters.
  --contract_number
    optional    string    body    Indicates the number of the contract associated with the order.The value can contain a maximum of 50 characters.
  --order_ext_params
    optional    string    body    Indicates the extended parameters.The value can contain a maximum of 5120 characters.
  --subscriptions.[N].rate_params
    optional    string    body    Indicates the rate params of subscription(The parameter is deprecated).json format,"[{'price': 'price','params': [the params of searching price],'unit': {'zh_CN': 'Chinese unit','en_US': 'english unit'}}]".The value can contain a maximum of 500000 characters.
```

## Examples

1. Run `hcloud ManageOneSCHCS CommitSubscriptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CommitSubscriptions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "attachment_key": "value",
    "comments": "value",
    "contract_number": "value",
    "operate_type": "value",
    "order_ext_params": "value",
    "project_id": "value",
    "region_id": "value",
    "subscriptions": [
      {
        "id": "value",
        "rate_params": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS CommitSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_details": "123",
  "expected_total": 1,
  "purchases": [
    {
      "subscription_id": "377649ff-d112-4e22-b270-e89a57a3ccad"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
