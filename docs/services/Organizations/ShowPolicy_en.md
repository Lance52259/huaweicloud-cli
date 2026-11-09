# ShowPolicy

This API is used to get the information about the specified policy. It can be called only from the organization's management account or from a member account that is a delegated administrator for a cloud service.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/policies/{{policy_id}}`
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
```

## Examples

```bash
hcloud Organizations ShowPolicy --cli-profile=profileName --policy_id=value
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
      "description": "auto0923161647582JIeTPolicydesc",
      "id": "p-scnsbv8byvfjp612ooojkdamzcgtp6l9",
      "is_builtin": false,
      "name": "auto0923161647583CXosPolicyName",
      "type": "service_control_policy",
      "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:policy:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/service_control_policy/p-b4wpejd02o66g0pvfinvsatp4t9krfum"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
