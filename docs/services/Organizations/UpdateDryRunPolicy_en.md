# UpdateDryRunPolicy

This API is used to update the name, description, or content of a dry-run policy. If no parameters are provided, the policy remains unchanged. You cannot change the policy type. It can be called only from the organization's management account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `PATCH /v1/organizations/dry-run-policies/{{policy_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language of the returned results.
  --policy_id
    required    string    path    Unique ID of the policy.
  --content
    optional    string    body    Policy text content to be added to the new policy.
  --description
    optional    string    body    Optional description to be assigned to the policy.
  --name
    optional    string    body    Name to be assigned to the policy.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Organizations UpdateDryRunPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations UpdateDryRunPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "content": "string",
    "description": "string",
    "name": "string"
  },
  "path": {
    "policy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Organizations UpdateDryRunPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

```json
{
  "policy": {
    "content": "{\"Version\":\"5.0\",\"Statement\":[{\"Sid\":\"Statement1\",\"Effect\":\"Allow\",\"Action\":[\"*\"],\"Resource\":[\"*\"]}]}",
    "policy_summary": {
      "description": "newdesc",
      "id": "p-xce633owqm0o1c929wno7l850z2rdr4m",
      "is_builtin": false,
      "name": "auto09231619598990t1HPolicyName",
      "type": "service_control_policy",
      "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:policy:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/service_control_policy/p-b4wpejd02o66g0pvfinvsatp4t9krfum"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
