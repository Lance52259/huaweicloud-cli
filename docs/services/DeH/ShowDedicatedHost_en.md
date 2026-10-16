# ShowDedicatedHost

Querying Details About a DeH.

- Service: DeH (DeH)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/dedicated-hosts/{{dedicated_host_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dedicated_host_id
    required    string    path    -
```

## Examples

```bash
hcloud DeH ShowDedicatedHost --cli-profile=profileName --project_id=value --dedicated_host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  dedicated_host.dedicated_host_id
    string    -
  dedicated_host.name
    string    -
  dedicated_host.auto_placement
    string    -
  dedicated_host.availability_zone
    string    -
  dedicated_host.project_id
    string    -
  dedicated_host.host_properties.host_type
    string    -
  dedicated_host.host_properties.host_type_name
    string    -
  dedicated_host.host_properties.vcpus
    integer    -
  dedicated_host.host_properties.cores
    integer    -
  dedicated_host.host_properties.sockets
    integer    -
  dedicated_host.host_properties.memory
    integer    -
  dedicated_host.host_properties.available_instance_capacities.[N].flavor
    string    -
  dedicated_host.state
    string    -
  dedicated_host.available_vcpus
    integer    -
  dedicated_host.available_memory
    integer    -
  dedicated_host.allocated_at
    string    -
  dedicated_host.released_at
    string    -
  dedicated_host.instance_total
    integer    -
  dedicated_host.instance_uuids.[N]
    array<string>    -
  dedicated_host.tags
    object    -
  dedicated_host.sys_tags
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dedicated_host": {
    "allocated_at": "2019-06-29T07:50:54Z",
    "auto_placement": "on",
    "availability_zone": "az2.dc2",
    "available_memory": 335360,
    "available_vcpus": 71,
    "csd_host": "6B4D83EA-8DBD-064F-863E-80A073AE259F",
    "csg_host": "az2.dc2",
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
