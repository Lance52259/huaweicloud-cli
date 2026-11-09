# CreateDryRunPolicy

This API is used to create a dry-run policy of a specified type. It can be called only from the organization's management account

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/dry-run-policies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language of the returned results.
  --content
    required    string    body    Policy text content to be added to the new policy.
  --description
    required    string    body    Optional description to be assigned to the policy.
  --name
    required    string    body    Name to be assigned to the policy.
  --type
    required    string    body    Type of the policy to be created. It can be service_control_policy.
  --tags.[N].key
    optional    string    body    Identifier or name of the tag key.
  --tags.[N].value
    optional    string    body    String value associated with the tag key. You can set the tag value to an empty string, but cannot set it to NULL.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Organizations CreateDryRunPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations CreateDryRunPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "content": "string",
    "description": "string",
    "name": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "type": "service_control_policy"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Organizations CreateDryRunPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  policy.content
    string    Text content of the policy.
  policy.policy_summary.is_builtin
    boolean    A boolean value indicating whether the specified policy is a system policy. If the value is true, the policy is a system policy. You can attach the policy to roots, OUs, or accounts, but you cannot edit it.
  policy.policy_summary.description
    string    Description of the policy.
  policy.policy_summary.id
    string    Unique ID of the policy.
  policy.policy_summary.urn
    string    Uniform resource name of the policy.
  policy.policy_summary.name
    string    Name of the policy.
  policy.policy_summary.type
    string    Policy type. It can be service_control_policy or tag_policy.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "policy": {
    "content": "{\"Version\":\"5.0\",\"Statement\":[{\"Sid\":\"Statement1\",\"Effect\":\"Allow\",\"Action\":[\"*\"],\"Resource\":[\"*\"]}]}",
    "policy_summary": {
      "description": "auto0923160642938XHxSPolicydesc",
      "id": "p-b4wpejd02o66g0pvfinvsatp4t9krfum",
      "is_builtin": false,
      "name": "auto092316064293806EYPolicyName",
      "type": "service_control_policy",
      "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:policy:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/service_control_policy/p-b4wpejd02o66g0pvfinvsatp4t9krfum"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
