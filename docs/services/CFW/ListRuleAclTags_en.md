# ListRuleAclTags

This API is used to query rule tags.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v2/{{project_id}}/cfw-acl/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    **Definition**:
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**:
    N/A
    **Range**:
    32-bit UUID
    **Default Value**:
    N/A
  --limit
    required    integer    query    **Definition**:
    Number of records displayed on each page.
    **Constraints**:
    Must be digits
    **Range**:
    1-1024
    **Default Value**:
    N/A
  --offset
    required    integer    query    **Definition**:
    Offset, which specifies the start position of the record to be returned.
    **Constraints**:
    Must be digits
    **Range**:
    Greater than or equal to 0
    **Default Value**:
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**:
    Enterprise project ID. If you plan enterprise projects based on your organization's plan, each enterprise project will have such an ID. After this parameter is configured, you can filter assets by enterprise project. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListRuleAclTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListRuleAclTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListRuleAclTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.offset
    integer    **Definition**:
    Offset, which specifies the start position of the record to be returned.
    **Range**:
    Greater than or equal to 0
  data.limit
    integer    **Definition**:
    Number of records displayed on each page.
    **Range**:
    1-1024
  data.total
    integer    **Definition**:
    Total number of rule tags.
    **Range**:
    Greater than 0
  data.records.[N].tag_id
    string    **Definition**:
    Rule ID
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].tag_key
    string    **Definition**:
    Rule tag key.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].tag_value
    string    **Definition**:
    Rule tag value.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 1000,
    "offset": 0,
    "records": [
      {
        "tag_id": "98fdf013-e7ad-4581-9c71-6de04c76a18f",
        "tag_key": "1",
        "tag_value": "1"
      },
      {
        "tag_id": "36e6fbfe-7fcd-48be-872b-4f6074e1e4e8",
        "tag_key": "1",
        "tag_value": "2"
      },
      {
        "tag_id": "0bf41046-6587-42f2-8399-a6864022b504",
        "tag_key": "Test",
        "tag_value": "Test"
      }
    ],
    "total": 3
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
