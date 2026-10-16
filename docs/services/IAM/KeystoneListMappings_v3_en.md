# KeystoneListMappings

This API is used to list all mappings.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/OS-FEDERATION/mappings`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud IAM KeystoneListMappings/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  links.self
    string    Resource link.
  links.previous
    string    Previous resource link.
  links.next
    string    Next resource link.
  mappings.[N].id
    string    Mapping ID.
  mappings.[N].links.self
    string    Resource link.
  mappings.[N].rules.[N].local.[N].user.name
    string    Name of a federated user on the cloud platform
  mappings.[N].rules.[N].local.[N].group.name
    string    User group to which the federated user belongs on the cloud platform
  mappings.[N].rules.[N].remote.[N].type
    string    Attribute in the IdP assertion.
  mappings.[N].rules.[N].remote.[N].any_one_of.[N]
    array<string>    The rule is matched only if the specified strings appear in the attribute type. The condition result is Boolean rather than the argument that is passed as input. In a remote array, any_one_of and not_any_of are mutually exclusive and cannot be set at the same time.
  mappings.[N].rules.[N].remote.[N].not_any_of.[N]
    array<string>    The rule is matched only if the specified strings do not appear in the attribute type. The condition result is Boolean rather than the argument that is passed as input. In a remote array, any_one_of and not_any_of are mutually exclusive and cannot be set at the same time.
  mappings.[N].rules.[N].remote.[N].regex
    boolean    Whether the value of any_one_of or not_any_of at the same level supports regular expressions. Value true means supported, and value false (default) means not supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/mappings"
  },
  "mappings": [
    {
      "id": "ACME",
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/mappings/ACME"
      },
      "rules": [
        {
          "local": [
            {
              "user": {
                "name": "LocalUser"
              }
            },
            {
              "group": {
                "name": "LocalGroup"
              }
            }
          ],
          "remote": [
            {
              "type": "UserName"
            },
            {
              "not_any_of": [
                "Contractor",
                "Guest"
              ],
              "type": "orgPersonType"
            }
          ]
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
