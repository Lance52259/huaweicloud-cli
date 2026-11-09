# ListClouddcnSubnetsFilterTags

This API is used to query CloudDCN subnets by tag.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/clouddcn-subnets/resource-instances/filter`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Specifies the number of records on each page.
  --offset
    optional    integer    query    Specifies the start page number.
  --tags.[N].key
    optional    string    body    Specifies the tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --tags.[N].values.[N]
    optional    array<string>    body    Specifies the tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListClouddcnSubnetsFilterTags/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListClouddcnSubnetsFilterTags/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "tags": [
      {
        "key": "key",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListClouddcnSubnetsFilterTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].resource_detail
    object    Specifies the details of the CloudDCN subnet.
  resources.[N].tags.[N].key
    string    1. Tag key.
    2. A tag key contains a maximum of 36 Unicode characters. A tag key cannot be left blank. It cannot contain non-printable ASCII characters (0–31) or the following special characters: asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), or equal signs (=).
  resources.[N].tags.[N].value
    string    1. Tag value
    2. A tag value contains a maximum of 43 Unicode characters and can be left blank. It cannot contain non-printable ASCII characters (0–31) or the following special characters: asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), or equal signs (=).
  resources.[N].resource_name
    string    Specifies the CloudDCN subnet name.
  total_count
    integer    Specifies the number of CloudDCN subnets in the list.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
