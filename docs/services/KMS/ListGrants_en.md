# ListGrants

- Description: This API is used to query the grant list of a key.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/list-grants`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key_id
    required    string    body    Key ID. It should be 36 bytes and match the regular expression ^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$.
    Example: 0d0466b0-e727-4d9c-b35d-f84bb474a37f
  --limit
    optional    string    body    Number of returned grant records. If the number of retrieved results is greater than this value, **true** is returned for the response parameter **truncated**, indicating that multiple pages of results are retrieved.
    The value cannot exceed the maximum number of grants. Example: **100**
  --marker
    optional    string    body    Start position of pagination query.
    If **truncated** is **true** in the response, you can send consecutive requests to obtain more records. Set **marker** to the value of **next_marker** in the response. Example: 10
  --sequence
    optional    string    body    36-byte sequence number of a request message.
    Example: 919c82d4-8046-4722-9094-35c3c6524cff
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS ListGrants --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS ListGrants --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "key_id": "string",
    "limit": "string",
    "marker": "string",
    "sequence": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS ListGrants --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  grants.[N].key_id
    string    Key ID.
  grants.[N].grant_id
    string    Grant ID, which contains 64 bytes.
  grants.[N].grantee_principal
    string    Indicates the ID of the authorized user. The value is between 1 to 64 bytes and meets the regular expression **^[a-zA-Z0-9]{1,64}$**.
    Example: 0d0466b00d0466b00d0466b00d0466b0
  grants.[N].grantee_principal_type
    string    Authorization type.
    Values: **user** or **domain**
  grants.[N].operations.[N]
    array<string>    List of granted operations.
    Values: **create-datakey**, **create-datakey-without-plaintext**, **encrypt-datakey**, **decrypt-datakey**, **describe-key**, **create-grant**, **retire-grant**, **encrypt-data**, **decrypt-data**
    A value containing only create-grant is invalid.
     - create-datakey: Creating a DEK
     - create-datakey-without-plaintext: Creating a Plaintext-free DEK
     - encrypt-datakey: Encrypting a DEK
     - decrypt-datakey: Decrypting a DEK
     - describe-key: Querying Key Details
     - retire-grant: Creating a Grant
     - encrypt-data: Encrypting Data
     - decrypt-data: Decrypting Data
  grants.[N].issuing_principal
    string    Indicates the ID of the user who created the grant. The value is between 1 to 64 bytes and meets the regular expression **^[a-zA-Z0-9]{1,64}$**.
    Example: 0d0466b00d0466b00d0466b00d0466b0
  grants.[N].creation_date
    string    Creation time. The value is a timestamp expressed in the number of seconds since 00:00:00 UTC on January 1, 1970.
    Example: 1497341531000
  grants.[N].name
    string    Grant name. The value can contain 1 to 255 characters and matches the regular expression **^[a-zA-Z0-9:/_-]{1,255}$**.
  grants.[N].retiring_principal
    string    Indicates the ID of the retiring user. The value is between 1 to 64 bytes and meets the regular expression **^[a-zA-Z0-9]{1,64}$**.
    Example: 0d0466b00d0466b00d0466b00d0466b0
  next_marker
    string    Value of **marker** used for obtaining the next page of results.
    If **truncated** is **false**, **next_marker** is left blank.
  truncated
    string    Whether there is a next page of results:
     - true: There is a next page.
     - false: This is the last page.
  total
    integer    Total number of grants.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "grants": [
    {
      "creation_date": "1597062260000",
      "grant_id": "dd3f03e9229a5e47a41be6c27a630e60d5cbdbad2be89465d63109ad034db7d8",
      "grantee_principal": "13gg44z4g2sglzk0egw0u726zoyzvrs8",
      "grantee_principal_type": "user",
      "issuing_principal": "8b961fb414344d59825ba0c8c008c815",
      "key_id": "737fd52b-36c4-4c91-972e-f6e202de9f6e",
      "name": "13gg44z4g2sglzk0egw0u726zoyzvrs8",
      "operations": [
        "create-datakey",
        "describe-key"
      ]
    }
  ],
  "next_marker": "",
  "total": 1,
  "truncated": "false"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
