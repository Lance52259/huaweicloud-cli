# BatchUpdateSubscriptionsFilterPolices

This API is used to update the message filter policies of subscribers.

- Service: SMN (SMN)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/notifications/subscriptions/filter_polices`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --polices.[N].filter_polices.[N].name
    required    string    body    Specifies the filter policy name.
    The name can contain 1 to 32 characters, including lowercase letters, digits, and underscores (\_). It cannot start with **smn_** or an underscore, cannot end with an underscore, and cannot contain consecutive underscores.
  --polices.[N].filter_polices.[N].string_equals.[N]
    required    array<string>    body    Specifies the string array for exact match. An array can contain 1 to 10 strings. The array content must be unique. The string cannot be **null** or an empty string "". A string can contain 1 to 32 characters, including letters, digits, and underscores (_).
  --polices.[N].subscription_urn
    required    string    body    Specifies the resource identifier of the subscriber, which is unique. To obtain the resource identifier, see [Querying Subscribers](ListSubscriptions.xml).
```

## Examples

1. Run `hcloud SMN BatchUpdateSubscriptionsFilterPolices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN BatchUpdateSubscriptionsFilterPolices --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "polices": [
      {
        "filter_polices": [
          {
            "name": "value",
            "string_equals": [
              {}
            ]
          }
        ],
        "subscription_urn": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SMN BatchUpdateSubscriptionsFilterPolices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  batch_result.[N].code
    string    Specifies the returned code.
  batch_result.[N].message
    string    Specifies the code message.
  batch_result.[N].subscription_urn
    string    Specifies the subscriber URN.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "batch_result": [
    {
      "code": "SMN.00011027",
      "message": "Parameter: subscription_urn is invalid.",
      "subscription_urn": "urn:smn:regionId:98386b0630aa41d990d4729497fcd7ba:test:90b22be1efab4cd6924703c5b228e59f"
    },
    {
      "code": "SMN.00011027",
      "message": "Parameter: subscription_urn is invalid.",
      "subscription_urn": "urn:smn:regionId:98386b0630aa41d990d4729497fcd7ba:test:c872b769e60d45f682f1da44eb4dbee3"
    }
  ],
  "request_id": "be368401641b406d8c28a79915ba3589"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
