# NovaUpdateServer

This API is used to modify ECS information. Only the name and description of an ECS can be modified.

- Service: ECS (ECS)
- API Version: v2
- Request: `PUT /v2.1/{{project_id}}/servers/{{server_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --server_id
    required    string    path    Specifies the ECS ID.
  --server.description
    optional    string    body    Describes the ECS. The value contains a maximum of 255 bytes.
    
    This parameter is supported in microversion 2.19 and later.
  --server.name
    optional    string    body    Specifies the name of the modified ECS.
    
    The length is greater than 0 and less than 256
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS NovaUpdateServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS NovaUpdateServer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "server": {
      "description": "test server",
      "name": "test"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS NovaUpdateServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  server.tenant_id
    string    Specifies the tenant or project ID.
  server.image
    string    Specifies the image ID.
  server.accessIPv4
    string    Reserved
  server.accessIPv6
    string    Reserved
  server.metadata.{*}
    string    Specifies the ECS metadata.
  server.addresses.{*}.[N].addr
    string    Specifies the IP address.
  server.addresses.{*}.[N].version
    integer    Specifies the IP address version. The value of this parameter can be 4 or 6.
  server.created
    string    Specifies the time when the ECS was created. The time is in the format of '2019-05-22T03:19:19Z'.
  server.hostId
    string    Specifies the host ID of the ECS.
  server.flavor.id
    string    Specifies the ECS ID.
    
    This parameter is not supported in microversion 2.47 and later.
  server.flavor.links.[N].href
    string    Specifies the links of the corresponding resources.
  server.flavor.links.[N].rel
    string    self: A self link contains a versioned link to the resource. Use these links when the link is followed immediately.
    bookmark: A bookmark link provides a permanent link to a resource that is appropriate for long term storage.
    alternate: An alternate link can contain an alternate representation of the resource. For example, an OpenStack Compute image might have an alternate representation in the OpenStack Image service.
  server.flavor.vcpus
    integer    Specifies the number of vCPUs in the ECS flavor.
    
    This parameter is supported in microversion 2.47 and later.
  server.flavor.ram
    integer    Specifies the memory size (MB) in the ECS flavor.
    
    This parameter is supported in microversion 2.47 and later.
  server.flavor.disk
    integer    Specifies the system disk size in the ECS flavor. Value 0 indicates that the disk size is not limited.
    
    This parameter is supported in microversion 2.47 and later.
  server.flavor.ephemeral
    integer    Reserved
    
    This parameter is supported in microversion 2.47 and later.
  server.flavor.swap
    integer    Reserved
    
    This parameter is supported in microversion 2.47 and later.
  server.flavor.original_name
    string    Specifies the name of the ECS flavor.
    
    This parameter is supported in microversion 2.47 and later.
  server.flavor.extra_specs.{*}
    string    Extended flavor field
    
    This parameter is supported in microversion 2.47 and later.
  server.OS-DCF:diskConfig
    string    Specifies the disk configuration mode. This is an extended attribute. This field is valid for the ECS started using an image.
  server.user_id
    string    Specifies the ID of the user to which an ECS belongs.
  server.name
    string    Specifies the modified name of the ECS.
  server.progress
    integer    Reserved
  server.links.[N].href
    string    Specifies the links of the corresponding resources.
  server.links.[N].rel
    string    self: A self link contains a versioned link to the resource. Use these links when the link is followed immediately.
    bookmark: A bookmark link provides a permanent link to a resource that is appropriate for long term storage.
    alternate: An alternate link can contain an alternate representation of the resource. For example, an OpenStack Compute image might have an alternate representation in the OpenStack Image service.
  server.id
    string    Specifies the unique ID of an ECS.
  server.updated
    string    Specifies the time when the ECS was updated last time.
    
    The time is in the format of "2019-05-22T03:19:19Z".
  server.locked
    boolean    Specifies the ECS lock status, which is True when the ECS is locked and False when the ECS is unlocked.
    
    This parameter is supported in microversion 2.9 and later.
  server.description
    string    Describes the ECS.This parameter is supported in microversion 2.19 and later.
  server.tags.[N]
    array<string>    Specifies ECS tags.
    
    This parameter is supported in microversion 2.26 and later. If the microversion is not used for query, the response does not contain the tags field.
    
    Tag functions have been upgraded on the public cloud. After the upgrade, the tag values returned by the system comply with the following rules:
    The key and value of a tag are connected using an equal sign (=), for example, key=value.
    If the value is empty, only the key is returned.
    The key and value of a tag are connected using an equal sign (=), for example, key=value.
    If the value is empty, only the key is returned.
  server.status
    string    Specifies the ECS status.
    
    Options:
    
    ACTIVE, BUILD, ERROR, HARD_REBOOT, MIGRATING, REBOOT, RESIZE, REVERT_RESIZE, SHELVED, SHELVED_OFFLOADED, SHUTOFF, UNKNOWN, and VERIFY_RESIZE
    For details, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "server": {
    "OS-DCF:diskConfig": "MANUAL",
    "accessIPv4": "",
    "accessIPv6": "",
    "addresses": {
      "03be5c1e-e05d-4905-a105-c3bd9b730bdc": [
        {
          "addr": "192.168.0.72",
          "version": 4
        }
      ]
    },
    "created": "2018-05-17T03:15:48Z",
    "flavor": {
      "id": "c3.1U1G",
      "links": [
        {
          "href": "https://None/7910a6e50b80402ba028c8d96c1b31fe/flavors/c3.1U1G",
          "rel": "bookmark"
        }
      ]
    },
    "hostId": "7dc82f6b1d406200fc63e395cf4829cbffcb49de0e9c75c5773f201f",
    "id": "1a19ef4f-be0a-4526-bf2f-14b4464d536a",
    "image": "",
    "links": [
      {
        "href": "https://None/v2/7910a6e50b80402ba028c8d96c1b31fe/servers/1a19ef4f-be0a-4526-bf2f-14b4464d536a",
        "rel": "self"
      },
      {
        "href": "https://None/7910a6e50b80402ba028c8d96c1b31fe/servers/1a19ef4f-be0a-4526-bf2f-14b4464d536a",
        "rel": "bookmark"
      }
    ],
    "metadata": {},
    "name": "new-server-test",
    "progress": 0,
    "status": "ACTIVE",
    "tenant_id": "7910a6e50b80402ba028c8d96c1b31fe",
    "updated": "2018-05-21T00:36:27Z",
    "user_id": "d698a78532ca430f8daec1858f2b500e"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
