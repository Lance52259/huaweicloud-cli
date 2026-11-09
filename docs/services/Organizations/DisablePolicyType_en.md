# DisablePolicyType

This API is used to disable a policy type in a root. A policy of a specific type can be attached to entities in a root only if that policy type is enabled in the root. After you call this API, you can no longer attach any policies of the specified type to that root or any OU or account in the root. This is an asynchronous request executed in the background. You can use ListRoots to view the status of the policy types for the specified root. This API can be called only from the organization's management account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/policies/disable`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_type
    required    string    body    Name of a policy type. It can be service_control_policy or tag_policy.
  --root_id
    required    string    body    Unique ID of a root.
```

## Examples

```bash
hcloud Organizations DisablePolicyType --cli-profile=profileName --policy_type=value --root_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  root.id
    string    Unique ID of a root.
  root.urn
    string    Uniform resource name of the root.
  root.name
    string    Root name.
  root.policy_types.[N].status
    string    Status of the policy type associated with a root. To attach a policy of a specified type to a root or an OU or account in the root, the policy must be available in the organization and enabled for the root.
  root.policy_types.[N].type
    string    Name of a policy type. It can be service_control_policy or tag_policy.
  root.created_at
    string    Time when a root was created.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "root": {
    "created_at": "2022-09-22T02:23:21Z",
    "id": "05261f923e80d3890f33c0056e9b3f80",
    "name": "paas_iam_573331",
    "policy_types": [
      {
        "status": "enabled",
        "type": "service_control_policy"
      }
    ],
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:policy:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/service_control_policy/p-b4wpejd02o66g0pvfinvsatp4t9krfum"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
