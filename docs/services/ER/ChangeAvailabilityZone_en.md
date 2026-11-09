# ChangeAvailabilityZone

This API is used to change enterprise router AZs. The AZs can be changed only when the enterprise router is in the **available state**.

- Service: ER (ER)
- API Version: v3
- Request: `POST /v3/{{project_id}}/enterprise-router/instances/{{er_id}}/change-availability-zone-ids`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --er_id
    required    string    path    Enterprise router ID
  --availability_zone_ids.[N]
    required    array<string>    body    AZs where the enterprise router is located
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER ChangeAvailabilityZone --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER ChangeAvailabilityZone --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone_ids": [
      {}
    ]
  },
  "path": {
    "er_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ER ChangeAvailabilityZone --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  instance.id
    string    Enterprise router ID
  instance.name
    string    Enterprise router name
  instance.description
    string    Supplementary information about an enterprise router
  instance.state
    string    Running status
  instance.tags.[N].key
    string    Tag key. The value can contain a maximum of 36 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_).
  instance.tags.[N].value
    string    Tag value. The value can contain a maximum of 43 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), periods (.).
  instance.charge_mode
    string    Billing mode: Pay-per-use
  instance.created_at
    string    Creation time
  instance.updated_at
    string    Update time
  instance.enterprise_project_id
    string    Enterprise project ID
  instance.project_id
    string    Project ID
  instance.asn
    integer    Enterprise router BGP ASN
  instance.enable_default_propagation
    boolean    Whether to enable the Default Route Table Propagation function. The default value is false, indicating that the function is disabled.
  instance.enable_default_association
    boolean    Whether to enable the Default Route Table Association function. The default value is false, indicating that the function is disabled.
  instance.default_propagation_route_table_id
    string    Default propagation route table ID
  instance.default_association_route_table_id
    string    Default association route table ID
  instance.availability_zone_ids.[N]
    array<string>    AZs where the enterprise router is located
  instance.auto_accept_shared_attachments
    boolean    Whether to automatically accept shared attachments. The default value is false, indicating that the function is disabled.
  instance.domain_id
    string    domain id
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "instance": {
    "asn": 64512,
    "availability_zone_ids": [
      "az1"
    ],
    "created_at": "2019-09-06 02:11:13Z",
    "default_association_route_table_id": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "default_propagation_route_table_id": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "description": "this is my first enterprise router",
    "enable_default_association": true,
    "enable_default_propagation": true,
    "id": "94c2b814-99dc-939a-e811-ae84c61ea3ff",
    "name": "my_er",
    "project_id": "08d5a9564a704afda6039ae2babbef3c",
    "state": "pending",
    "updated_at": "2019-09-06 02:11:13Z"
  },
  "request_id": "5f7f738f-453c-40b1-be26-28e7b9e390c2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
