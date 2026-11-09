# UpdateServer

This API is used to modify ECS information. Only the name, description, and hostname of an ECS can be modified currently.

- Service: ECS (ECS)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/cloudservers/{{server_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --server.description
    optional    string    body    Describes the ECS.
    
    The value consists of 0-85 characters and cannot contain brackets (<>).
  --server.hostname
    optional    string    body    Specifies the ECS hostname.
    
    The name consists of 1-64 characters. It can be segmented using periods (.). Only letters, digits, and hyphens (-) are allowed in each segment. A name cannot contain consecutive periods (.) or hyphens (-), and cannot start or end with a period (.) or hyphen (-). Additionally, the combinations of (.-) and (-.) are not allowed.
  --server.name
    optional    string    body    Specifies the name of the modified ECS.
    
    The parameter value consists of 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), periods (.).
  --server.security_options.secure_boot_enabled
    optional    boolean    body    Specifies the instance of security boot, which determines whether to enable secure boot
  --server.security_options.tpm_enabled
    optional    boolean    body    Specifies the instance of tpm security boot, which determines whether to enable tpm secure boot
  --server.user_data
    optional    string    body    Specifies the user data to be injected during the ECS modification. Text and text files can be injected.
    
    Examples
    
    Before base64 encoding:
      Linux
        #!/bin/bash
        echo user_test > /home/user.txt
      Windows
        rem cmd
        echo 111 > c:\aaa.txt
    
    After base64 encoding:
      Linux
        IyEvYmluL2Jhc2gKZWNobyB1c2VyX3Rlc3QgPiAvaG9tZS91c2VyLnR4dA==
      Windows
        cmVtIGNtZA0KZWNobyAxMTEgJmd0OyBjOlxhYWEudHh0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS UpdateServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS UpdateServer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "server": {
      "description": "new server test",
      "hostname": "new-server",
      "name": "string",
      "security_options": {
        "secure_boot_enabled": true,
        "tpm_enabled": true
      },
      "user_data": "IyEvYmluL2Jhc2gKZWNobyB1c2VyX3Rlc3QgPiAvaG9tZS91c2VyLnR4dA=="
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
hcloud ECS UpdateServer --cli-profile=profileName --cli-jsonInput=request.json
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
  server.addresses.{*}.[N].version
    integer    Specifies the type of an IP address. The value of this parameter can be 4 or 6.
    
    4: The type of the IP address is IPv4.
    6: The type of the IP address is IPv6.
  server.addresses.{*}.[N].addr
    string    Specifies the IP address.
  server.created
    string    Specifies the time when the ECS was created.
    The time is in the format of "2019-05-22T03:19:19Z".
  server.hostId
    string    Specifies the host ID of the ECS.
  server.flavor.id
    string    Specifies the ECS ID.
  server.flavor.links.[N].href
    string    Provides the corresponding shortcut link.
  server.flavor.links.[N].rel
    string    Specifies the shortcut link marker name.
  server.OS-DCF:diskConfig
    string    Specifies the disk configuration mode. This is an extended attribute. This field is valid for the ECS started using an image.
  server.user_id
    string    Specifies the ID of the user to which an ECS belongs.
  server.name
    string    Specifies the name of the modified ECS.
  server.progress
    integer    Reserved
  server.links.[N].href
    string    Provides the corresponding shortcut link.
  server.links.[N].rel
    string    Specifies the shortcut link marker name.
  server.id
    string    Specifies the unique ID of an ECS.
  server.updated
    string    Specifies the time when the ECS was updated last time.
    
    The time is in the format of "2019-05-22T03:19:19Z".
  server.locked
    boolean    Specifies the ECS lock status, which is True when the ECS is locked and False when the ECS is unlocked.
    
    This parameter is supported in microversion 2.9 and later.
  server.description
    string    Describes the ECS. This parameter is supported in microversion 2.19 and later.
  server.tags.[N]
    array<string>    Specifies ECS tags.
    
    This parameter is supported in microversion 2.26 and later. If the microversion is not used for query, the response does not contain the tags field.
    
    Tag functions have been upgraded on the public cloud. After the upgrade, the tag values returned by the system comply with the following rules:
    The key and value of a tag are connected using an equal sign (=), for example, key=value.
    If the value is empty, only the key is returned.
  server.status
    string    Specifies the ECS status.
    
    Options:
    
    ACTIVE, BUILD, ERROR, HARD_REBOOT, MIGRATING, REBOOT, RESIZE, REVERT_RESIZE, SHELVED, SHELVED_OFFLOADED, SHUTOFF, UNKNOWN, and VERIFY_RESIZE
    
    For details, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html).
  server.OS-EXT-SRV-ATTR:user_data
    string    Specifies the user data (information after encoding) configured during ECS creation.
  server.OS-EXT-SRV-ATTR:hostname
    string    Specifies the ECS hostname.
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
      "01d7aef8-442b-408e-b82f-13afff51e4e4": [
        {
          "addr": "192.168.26.22",
          "version": 4
        }
      ]
    },
    "created": "2019-04-25T11:52:53Z",
    "flavor": {
      "id": "s2.large.2",
      "links": [
        {
          "href": "https://None/66c860cb130b465fbafcdee43fb09c64/flavors/s2.large.2",
          "rel": "bookmark"
        }
      ]
    },
    "hostId": "57d278e7c53d07cd34fad3ba4fdc9f3d779017d0879726d83b45a22a",
    "id": "24930df0-db4c-4a8b-8914-d0bd558564b0",
    "image": "",
    "links": [
      {
        "href": "https://None/v2/66c860cb130b465fbafcdee43fb09c64/servers/24930df0-db4c-4a8b-8914-d0bd558564b0",
        "rel": "self"
      },
      {
        "href": "https://None/66c860cb130b465fbafcdee43fb09c64/servers/24930df0-db4c-4a8b-8914-d0bd558564b0",
        "rel": "bookmark"
      }
    ],
    "metadata": {
      "virtual_env_type": "FusionCompute"
    },
    "name": "new-test-hostname0000",
    "progress": 0,
    "status": "ACTIVE",
    "tenant_id": "66c860cb130b465fbafcdee43fb09c64",
    "updated": "2019-04-28T08:15:36Z",
    "user_id": "f88581d53be64716a985c66ca28c75f6"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
