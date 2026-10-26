# ListSubscriptions

This API is used to query the list of all subscriptions by page. The list is sorted by subscription adding time in ascending order. You can specify offset and limit. If no subscription has been added to the topic, an empty list is returned.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notifications/subscriptions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --endpoint
    optional    string    query    Specifies the subscription endpoint.
  --fuzzy_remark
    optional    string    query    Specifies the subscription remark for fuzzy match. The value can contain up to 128 bytes.
  --limit
    optional    integer    query    Specifies the maximum number of records in each query.
    
    The number ranges from 1 to 100 and is generally 10, 20, or 50. Specifies the number of resources returned on each page. The default number is 100.
  --offset
    optional    integer    query    Specifies the offset.
    
    If the offset is an integer greater than 0 but less than the number of resources, all resources in excess of this offset will be queried. The default offset is 0.
  --protocol
    optional    string    query    Specifies the protocol name. The enumerated values are http, https, sms, email, functionstage.
  --status
    optional    integer    query    Specifies the subscription status.
    0: The subscription has not been confirmed.
    1: The subscription has been confirmed.
    2: Confirmation is not required.
    3: The subscription was canceled.
    4: The subscription was deleted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN ListSubscriptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN ListSubscriptions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "endpoint": "value",
    "fuzzy_remark": "value",
    "limit": 1,
    "offset": 1,
    "protocol": "value",
    "status": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN ListSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  subscription_count
    integer    Specifies the number of subscriptions.
  subscriptions.[N].topic_urn
    string    Specifies the resource identifier of the topic, which is unique.
  subscriptions.[N].protocol
    string    Specifies the subscription protocol. (Different protocols indicate different types of endpoints to receive messages.) The following protocols are supported:
    
    default
    
    email: The endpoints are email addresses.
    
    sms: The endpoints are phone numbers.
    
    functionstage: FunctionGraph (function) transmission protocol. The endpoints are functions.
    
    http and https: The endpoints are URLs.
  subscriptions.[N].subscription_urn
    string    Specifies the resource identifier of a subscription, which is unique.
  subscriptions.[N].owner
    string    Specifies the project ID of the topic creator.
  subscriptions.[N].endpoint
    string    Specifies the message receiving endpoint.
  subscriptions.[N].remark
    string    Specifies the remarks.
  subscriptions.[N].status
    integer    0 indicates that the subscription is not confirmed. 1 indicates that the subscription is confirmed. 3 indicates that the subscription is canceled.
  subscriptions.[N].filter_polices.[N].name
    string    Specifies the filter policy name.
    The name can contain 1 to 32 characters, including lowercase letters, digits, and underscores (\_). It cannot start with **smn_** or an underscore, cannot end with an underscore, and cannot contain consecutive underscores.
  subscriptions.[N].filter_polices.[N].string_equals.[N]
    array<string>    Specifies the string array for exact match. An array can contain 1 to 10 strings. The array content must be unique. The string cannot be **null** or an empty string "". A string can contain 1 to 32 characters, including letters, digits, and underscores (_).
  subscriptions.[N].extension.verification_code_enabled
    boolean    Specifies whether to enable sending SMS verification codes. The default value is **false**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085",
  "subscription_count": 2,
  "subscriptions": [
    {
      "endpoint": "xxxxxxxxxxx",
      "filter_polices": [
        {
          "name": "alarm",
          "string_equals": [
            "os",
            "process"
          ]
        },
        {
          "name": "service",
          "string_equals": [
            "api",
            "db"
          ]
        }
      ],
      "owner": "762bdb3251034f268af0e395c53ea09b",
      "protocol": "sms",
      "remark": "",
      "status": 0,
      "subscription_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ea09b:test_topic_v1:2e778e84408e44058e6cbc6d3c377837",
      "topic_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ea09b:test_topic_v1"
    },
    {
      "endpoint": "xx@example.com",
      "filter_polices": [
        {
          "name": "alarm",
          "string_equals": [
            "os",
            "process"
          ]
        },
        {
          "name": "service",
          "string_equals": [
            "api",
            "db"
          ]
        }
      ],
      "owner": "762bdb3251034f268af0e395c53ea09b",
      "protocol": "email",
      "remark": "",
      "status": 0,
      "subscription_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ea09b:test_topic_v1:a2d52a9f5c3b47f48c3fafb177a58796",
      "topic_urn": "urn:smn:regionId:762bdb3251034f268af0e395c53ea09b:test_topic_v1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
