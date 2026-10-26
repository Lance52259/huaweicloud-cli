# ListDomains

Obtain the list of domain names in a domain name group

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/domain-set/domains/{{domain_set_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_set_id
    required    string    path    **Definition**
    Domain name group ID, which can be obtained by calling the [API for querying the domain name group list](ListDomainSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    1-1024
    **Default Value**
    N/A
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    Greater than or equal to 0.
    **Default Value**
    0
  --domain_name
    optional    string    query    **Definition**
    Domain name.
    **Constraints**
    Domain name format. Example: www.example.com
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID. If you plan enterprise projects based on your organization's plan, each enterprise project will have such an ID. After this parameter is configured, you can filter assets by enterprise project. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListDomains --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListDomains --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_set_id": "value",
    "project_id": "value"
  },
  "query": {
    "domain_name": "value",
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
hcloud CFW ListDomains --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.limit
    integer    **Definition**
    Number of records displayed on each page.
    **Range**
    1-1024
  data.offset
    integer    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Range**
    Greater than or equal to 0.
  data.project_id
    string    **Definition**
    Project ID.
    **Range**
    N/A
  data.records.[N].domain_address_id
    string    **Definition**
    Domain name ID.
    **Range**
    N/A
  data.records.[N].domain_name
    string    **Definition**
    Domain name.
    **Range**
    N/A
  data.records.[N].description
    string    **Definition**
    Domain name description.
    **Range**
    N/A
  data.set_id
    string    **Definition**
    Domain name group ID.
    **Range**
    N/A
  data.total
    integer    **Definition**
    Total number of domain names.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 200,
    "offset": 0,
    "project_id": "14181c1245cf4fd786824efe1e2b9388",
    "records": [
      {
        "description": "",
        "domain_address_id": "6718279e-9761-4623-a48d-b16957b19e1b",
        "domain_name": "www.example.com"
      }
    ],
    "set_id": "78719348-6d79-477e-acec-676a29842ab2",
    "total": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
