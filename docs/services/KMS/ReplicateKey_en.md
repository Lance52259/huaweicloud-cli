# ReplicateKey

Replicating a key to a specified region.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/kms/keys/{{key_id}}/replicate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    required    string    path    ID of the key to be replicated, 36 bytes, meeting the regular expression matching requirement “^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”
    Example：0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --key_alias
    required    string    body    Specifies the alias of the new key.
  --key_id
    required    string    body    ID of the key to be replicated, 36 bytes, meeting the regular expression matching requirement “^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”
    Example：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --replica_project_id
    required    string    body    Specifies the project ID of the new key.
  --replica_region
    required    string    body    Code of the region to which the key is replicated to. Example: cn-north-4
  --enterprise_project_id
    optional    string    body    Specifies the enterprise project ID of the new key.
    - If the enterprise project function is not enabled, you do not need to set this parameter.
    - If the enterprise project function is enabled, you can set this parameter when creating a resource. If this parameter is not specified, the resource you create will be put under the default enterprise project (whose project ID is **0**).
    If you do not have the permission to create resources under the default enterprise project, an error will be reported.
  --key_description
    optional    string    body    Specifies the description of the new key.
  --tags.[N].key
    optional    string    body    Key.
    A tag key can contain a maximum of 36 Unicode characters. This parameter cannot be left blank. It cannot contain ASCII characters (0–31), asterisks (*), angle brackets (< and >), backslashes (\), and equal signs (=).
  --tags.[N].value
    optional    string    body    Value
    A tag value contains a maximum of 43 Unicode characters and can be left blank. It cannot contain ASCII characters (0–31), asterisks (*), angle brackets (< and >), backslashes (\), and equal signs (=).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS ReplicateKey --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS ReplicateKey --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enterprise_project_id": "string",
    "key_alias": "string",
    "key_description": "string",
    "key_id": "string",
    "replica_project_id": "string",
    "replica_region": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "key_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS ReplicateKey --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    ID of the key in the replication region. 36 bytes, meeting the regular expression matching requirement “^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”
    Example：0d0466b0-e727-4d9c-b35d-f84bb474a37f
  domain_id
    string    Domain ID.
  region
    string    Code of the region where the replication key belongs. Example: cn-north-4
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_id": "3bab8e245e854f68af5967c00dd43127",
  "key_id": "8e85c00f-f7d0-47c9-ac96-548f977d16ba",
  "region": "cn-north-4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
