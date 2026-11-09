# CreateVpcEgress

This API is used to create the configuration for the CAE environment to access the VPC.

- Service: CAE (CAE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cae/vpc-egress`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Environment-ID
    required    string    header    Environment ID.
    - To obtain an environment ID, see [Obtaining the Environment List](ListEnvironments.html) in CAE API Reference.
    - In the response, id under items indicates the environment ID.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID.
    - When an environment is created, it will be bound with an enterprise project ID.
    - Enter 0 or up to 36 characters in UUID format with hyphens (-).
    - If this parameter is not specified or set to 0, resources in the default enterprise project are queried.
    
    > For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Management User Guide](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).
  --api_version
    optional    string    body    API version. Fixed value: v1.
  --kind
    optional    string    body    API type. Fixed value: VpcEgress.
  --spec.cidrs.[N].cidr
    optional    string    body    Destination network CIDR.
  --spec.cidrs.[N].id
    optional    string    body    Configuration ID for the CAE environment to access the VPC.
  --spec.cidrs.[N].route_table_id
    optional    string    body    ID of the route table of the VPC in the CAE environment to which the destination network belongs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE CreateVpcEgress --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE CreateVpcEgress --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_version": "v1",
    "kind": "VpcEgress",
    "spec": {
      "cidrs": [
        {
          "cidr": "string",
          "id": "string",
          "route_table_id": "string"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CAE CreateVpcEgress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    API type. Fixed value: VpcEgress.
  spec.vpc_id
    string    VPC ID in the CAE environment.
  spec.subnet_id
    string    Subnet ID in the CAE environment.
  spec.cidrs.[N].cidr
    string    Destination network CIDR.
  spec.cidrs.[N].route_table_id
    string    ID of the route table of the VPC in the CAE environment to which the destination network belongs.
  spec.cidrs.[N].id
    string    Configuration ID for the CAE environment to access the VPC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"api_version\": \"v1\",\n    \"kind\": \"VpcEgress\",\n    \"spec\": {\n      \"vpc_id\": \"test_vpc_id\",\n      \"subnet_id\": \"test_subnet_id\",\n      \"cidrs\": [\n        {\n          \"cidr\": \"192.168.0.0/24\",\n          \"id\": \"test_id\",\n          \"route_table_id\": \"test_route_table_id\"\n        }  \n      ]\n    }\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
