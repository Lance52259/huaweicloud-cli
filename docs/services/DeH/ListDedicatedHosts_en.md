# ListDedicatedHosts

This API is used to query the DeH list.

- Service: DeH (DeH)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/dedicated-hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    optional    string    query    -
  --changes-since
    optional    string    query    -
  --dedicated_host_id
    optional    string    query    -
  --flavor
    optional    string    query    -
  --host_type
    optional    string    query    -
  --host_type_name
    optional    string    query    -
  --instance_uuid
    optional    string    query    -
  --limit
    optional    integer    query    -
  --marker
    optional    string    query    -
  --name
    optional    string    query    -
  --released_at
    optional    string    query    -
  --state
    optional    string    query    -
  --tags
    optional    string    query    -
  --tenant
    optional    string    query    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DeH ListDedicatedHosts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DeH ListDedicatedHosts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "changes-since": "value",
    "dedicated_host_id": "value",
    "flavor": "value",
    "host_type": "value",
    "host_type_name": "value",
    "instance_uuid": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "released_at": "value",
    "state": "value",
    "tags": "value",
    "tenant": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DeH ListDedicatedHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dedicated_hosts.[N].dedicated_host_id
    string    -
  dedicated_hosts.[N].name
    string    -
  dedicated_hosts.[N].auto_placement
    string    -
  dedicated_hosts.[N].availability_zone
    string    -
  dedicated_hosts.[N].project_id
    string    -
  dedicated_hosts.[N].host_properties.host_type
    string    -
  dedicated_hosts.[N].host_properties.host_type_name
    string    -
  dedicated_hosts.[N].host_properties.vcpus
    integer    -
  dedicated_hosts.[N].host_properties.cores
    integer    -
  dedicated_hosts.[N].host_properties.sockets
    integer    -
  dedicated_hosts.[N].host_properties.memory
    integer    -
  dedicated_hosts.[N].host_properties.available_instance_capacities.[N].flavor
    string    -
  dedicated_hosts.[N].state
    string    -
  dedicated_hosts.[N].available_vcpus
    integer    -
  dedicated_hosts.[N].available_memory
    integer    -
  dedicated_hosts.[N].allocated_at
    string    -
  dedicated_hosts.[N].released_at
    string    -
  dedicated_hosts.[N].instance_total
    integer    -
  dedicated_hosts.[N].instance_uuids.[N]
    array<string>    -
  dedicated_hosts.[N].tags
    object    -
  dedicated_hosts.[N].sys_tags
    object    -
  total
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dedicated_hosts": [
    {
      "allocated_at": "2019-06-29T07:50:54Z",
      "auto_placement": "on",
      "availability_zone": "az2.dc2",
      "available_memory": 335360,
      "available_vcpus": 71,
      "dedicated_host_id": "5e296a59-7128-403e-a9c6-50bb82f67525",
      "host_properties": {
        "available_instance_capacities": [
          {
            "flavor": "s1.xlagre"
          },
          {
            "flavor": "m1.medium"
          },
          {
            "flavor": "m1.small"
          },
          {
            "flavor": "m1.large"
          },
          {
            "flavor": "m1.tiny"
          },
          {
            "flavor": "test"
          },
          {
            "flavor": "m1.xlarge"
          }
        ],
        "cores": 12,
        "host_type": "general",
        "host_type_name": "General computing",
        "memory": 335872,
        "sockets": 2,
        "vcpus": 72
      },
      "instance_total": 1,
      "instance_uuids": [
        "18035957-0009-400a-bd76-2b43b496fe39"
      ],
      "lock": false,
      "metadata": {},
      "name": "test",
      "project_id": "5662d7fb3f2a4e2694d7161163a7ffa8",
      "released_at": "",
      "state": "available",
      "sys_tags": {
        "sys_enterprise_project_id": "0"
      },
      "tags": {}
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
