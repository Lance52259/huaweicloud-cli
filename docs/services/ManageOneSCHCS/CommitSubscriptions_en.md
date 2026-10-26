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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CommitSubscriptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CommitSubscriptions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CommitSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
