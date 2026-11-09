# KeystoneUpdateMapping

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to update a mapping.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PATCH /v3/OS-FEDERATION/mappings/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    string    path    ID of the mapping to be updated.
  --mapping.rules.[N].remote.[N].type
    required    string    body    Attribute in the IdP assertion.
  --mapping.rules.[N].local.[N].group.name
    optional    string    body    User group to which the federated user belongs on the cloud platform
  --mapping.rules.[N].local.[N].user.name
    optional    string    body    Name of a federated user on the cloud platform
  --mapping.rules.[N].remote.[N].any_one_of.[N]
    optional    array<string>    body    The rule is matched only if the specified strings appear in the attribute type. The condition result is Boolean rather than the argument that is passed as input. In a remote array, any_one_of and not_any_of are mutually exclusive and cannot be set at the same time.
  --mapping.rules.[N].remote.[N].not_any_of.[N]
    optional    array<string>    body    The rule is matched only if the specified strings do not appear in the attribute type. The condition result is Boolean rather than the argument that is passed as input. In a remote array, any_one_of and not_any_of are mutually exclusive and cannot be set at the same time.
  --mapping.rules.[N].remote.[N].regex
    optional    boolean    body    Whether the value of any_one_of or not_any_of at the same level supports regular expressions. Value true means supported, and value false (default) means not supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM KeystoneUpdateMapping/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM KeystoneUpdateMapping/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "mapping": {
      "rules": [
        {
          "local": [
            {
              "group": {
                "name": "LocalGroup"
              },
              "user": {
                "name": "LocalUser"
              }
            }
          ],
          "remote": [
            {
              "any_one_of": [
                {}
              ],
              "not_any_of": [
                {}
              ],
              "regex": false,
              "type": "UserName"
            }
          ]
        }
      ]
    }
  },
  "path": {
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM KeystoneUpdateMapping/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  mapping.id
    string    Mapping ID.
  mapping.links.self
    string    Resource link.
  mapping.rules.[N].local.[N].user.name
    string    Name of a federated user on the cloud platform
  mapping.rules.[N].local.[N].group.name
    string    User group to which the federated user belongs on the cloud platform
  mapping.rules.[N].remote.[N].type
    string    Attribute in the IdP assertion.
  mapping.rules.[N].remote.[N].any_one_of.[N]
    array<string>    The rule is matched only if the specified strings appear in the attribute type. The condition result is Boolean rather than the argument that is passed as input. In a remote array, any_one_of and not_any_of are mutually exclusive and cannot be set at the same time.
  mapping.rules.[N].remote.[N].not_any_of.[N]
    array<string>    The rule is matched only if the specified strings do not appear in the attribute type. The condition result is Boolean rather than the argument that is passed as input. In a remote array, any_one_of and not_any_of are mutually exclusive and cannot be set at the same time.
  mapping.rules.[N].remote.[N].regex
    boolean    Whether the value of any_one_of or not_any_of at the same level supports regular expressions. Value true means supported, and value false (default) means not supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "mapping": {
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
