# ListServicePublicDetails

This API is used to query public VPC endpoint services.
These services are created by O&M personnel and can be visible to and assessed by all users.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `GET /v1/{{project_id}}/vpc-endpoint-services/public`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --endpoint_service_name
    optional    string    query    Specifies the name of the public VPC endpoint service. The value is case-sensitive and supports fuzzy match.
  --id
    optional    string    query    Unique ID of the public VPC endpoint service.
  --limit
    optional    integer    query    Specifies the maximum number of public VPC endpoint services displayed on each page.
    The value ranges from 0 to 1000 and is generally 10, 20, or 50. The default number is 10.
  --offset
    optional    integer    query    Specifies the offset.
    All VPC endpoint services after this offset will be queried. The offset must be an integer greater than 0 but less than the number of VPC endpoint services.
  --sort_dir
    optional    string    query    Specifies the sorting method of VPC endpoint services, which can be:
    ● desc: VPC endpoint services are sorted in descending order.
    ● asc: VPC endpoint services are sorted in ascending order.
    The default method is desc.
  --sort_key
    optional    string    query    Specifies the sorting field of the VPC endpoint services, which can be:
    ● create_at: VPC endpoint services are sorted by creation time.
    ● update_at: VPC endpoint services are sorted by update time.
    The default field is create_at.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPCEP ListServicePublicDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP ListServicePublicDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "endpoint_service_name": "value",
    "id": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPCEP ListServicePublicDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  endpoint_services.[N].id
    string    Unique ID of the public VPC endpoint service.
  endpoint_services.[N].owner
    string    Specifies the owner of the VPC endpoint service.
  endpoint_services.[N].service_name
    string    Specifies the name of the public VPC endpoint service.
  endpoint_services.[N].service_type
    string    Specifies the type of the VPC endpoint service.
    ● gateway: VPC endpoint services of this type are configured by O&M personnel. You can use them directly without creating them by yourselves.
    ● interface: Cloud services configured by O&M personnel and private services created by yourselves are included. You cannot configure these cloud services, but can use them.
    You can create a VPC endpoint for accessing gateway and interface VPC endpoint services.
  endpoint_services.[N].created_at
    string    Specifies the creation time of the VPC endpoint service.
    The applied UTC time format is YYYYMM-DDTHH:MM:SSZ.
  endpoint_services.[N].is_charge
    boolean    Specifies whether the associated VPC endpoint carries a charge.
    ● true: The associated VPC endpoint needs to be charged.
    ● false: The associated VPC endpoint does not need to be charged.
  endpoint_services.[N].enable_policy
    boolean    Specifies whether the VPC endpoint policy is enabled.
    ● **false**: The VPC endpoint policy cannot be set.
    ● **true**: The VPC endpoint policy can be set.
    The default value is **false**.
    Specifies whether the VPC endpoint policy is enabled.
    ● **false**: The VPC endpoint policy cannot be set.
    ● **true**: The VPC endpoint policy can be set.
    The default value is **false**.
  total_count
    integer    Specifies the total number of public VPC endpoint services that meet the search criteria. The number is not affected by **limit** or **offset**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoint_services": [
    {
      "created_at": "2018-09-10T13:13:23Z",
      "id": "b0e22f6f-26f4-461c-b140-d873464d4fa0",
      "is_charge": "true",
      "owner": "example",
      "service_name": "test123",
      "service_type": "interface"
    },
    {
      "created_at": "2019-03-28T09:30:27Z",
      "id": "26391a76-546b-42a9-b2fc-496ec68c0e4d",
      "is_charge": "true",
      "owner": "example",
      "service_name": "OBS",
      "service_type": "gateway"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
