# CreateEastWestFirewall

This API is used to create an east-west firewall.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/firewall/east-west`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID. The ID is the enterprise project ID planned based on organization conditions. You can obtain the enterprise project ID by referring to [How Do I Obtain an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**
    If no enterprise project is enabled, the value is 0.
    **Range**
    N/A
    **Default Value**
    N/A
  --er_id
    required    string    body    **Definition**
    ID of the associated enterprise router in the outbound direction, which can be obtained by calling the API for querying the enterprise router list of the Enterprise Router service. Find the enterprise router ID in **instances.id** (The period [.] is used to separate different levels of objects).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --inspection_cidr
    required    string    body    **Definition**
    CIDR block used for creating an inspection VPC.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --mode
    required    string    body    **Definition**
    East-west firewall mode. Enter **er**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW CreateEastWestFirewall --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW CreateEastWestFirewall --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "er_id": "string",
    "inspection_cidr": "string",
    "mode": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW CreateEastWestFirewall --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**
    East-west protection ID, corresponding to the **object_id** field.
    **Range**
    N/A
  data.er.er_id
    string    **Definition**
    Enterprise router ID, which is referenced when east-west protection is created.
    **Range**
    N/A
  data.er.er_attach_id
    string    **Definition**
    Connection ID of an enterprise router. This connection is used to connect the firewall and the enterprise router. This field can be used to obtain the connection details on the connection management page after querying a specified enterprise router by its ID on the Enterprise Router page.
    **Range**
    N/A
  data.inspertion_vpc.vpc_id
    string    **Definition**
    ID of an inspection VPC.
    **Range**
    N/A
  data.inspertion_vpc.subnet_ids.[N]
    array<string>    **Definition**
    Subnet ID list of the created inspection VPC.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "er": {
      "er_attach_id": "bd62ddd3-5e20-482b-aefa-9e2940e2b1a9",
      "er_id": "f0f5275a-40aa-4d1e-ac78-2550f7818d43"
    },
    "id": "acc86ca7-818b-4c3d-8a9a-3915a2b21651",
    "inspertion_vpc": {
      "subnet_ids": [
        "294682a0-1e85-45f5-92c8-e52bee09c204",
        "a86277bb-35d5-4442-bc0b-2e9d4e6a9080",
        "95829240-14e0-47e6-b9e7-2ac228e7b00f"
      ],
      "vpc_id": "00672633-0466-4c35-99ef-5e3f5c813a4b"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
