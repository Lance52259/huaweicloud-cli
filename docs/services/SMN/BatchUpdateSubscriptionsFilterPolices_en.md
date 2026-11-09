# BatchUpdateSubscriptionsFilterPolices

This API is used to update the message filter policies of subscribers.

- Service: SMN (SMN)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/notifications/subscriptions/filter_polices`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN BatchUpdateSubscriptionsFilterPolices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN BatchUpdateSubscriptionsFilterPolices --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "polices": [
      {
        "filter_polices": [
          {
            "name": "string",
            "string_equals": [
              {}
            ]
          }
        ],
        "subscription_urn": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN BatchUpdateSubscriptionsFilterPolices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
