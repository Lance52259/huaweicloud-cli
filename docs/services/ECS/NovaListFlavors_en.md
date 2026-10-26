# NovaListFlavors

This API is used to query available ECS flavors. After receiving the request, Nova uses nova-api to view the flavors from the database.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --minDisk
    optional    integer    query    Specifies the minimum disk specification in the unit of GB. Only the ECSs with the disk specification greater than or equal to the minimum specification can be queried.
  --minRam
    optional    integer    query    Specifies the minimum RAM in the unit of MB. Only the ECSs with the RAM specification greater than or equal to the minimum specification can be queried.
  --sort_dir
    optional    string    query    Specifies the ascending (asc) or descending (desc) sorting. The default value is asc.
  --sort_key
    optional    string    query    Indicates a sorting field, the default value of which is flavorid.
    
    The value of this parameter can also be name, memory_mb, vcpus, root_gb, or flavorid.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS NovaListFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS NovaListFlavors --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "minDisk": 1,
    "minRam": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS NovaListFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flavors.[N].id
    string    Specifies the flavor ID.
  flavors.[N].links.[N].href
    string    Specifies the links of the corresponding resources.
  flavors.[N].links.[N].rel
    string    self: A self link contains a versioned link to the resource. Use these links when the link is followed immediately.
    bookmark: A bookmark link provides a permanent link to a resource that is appropriate for long term storage.
    alternate: An alternate link can contain an alternate representation of the resource. For example, an OpenStack Compute image might have an alternate representation in the OpenStack Image service.
  flavors.[N].name
    string    Specifies the flavor name.
  flavors_links.[N].href
    string    Provides the corresponding shortcut link.
  flavors_links.[N].rel
    string    Specifies the shortcut link marker name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "descrition": null,
      "id": "4",
      "links": [
        {
          "href": "http://192.168.82.222:8774/v2/9c53a566cb3443ab910cf0daebca90c4/flavors/4",
          "rel": "self"
        },
        {
          "href": "http://192.168.82.222:8774/9c53a566cb3443ab910cf0daebca90c4/flavors/4",
          "rel": "bookmark"
        }
      ],
      "name": "m1.large"
    },
    {
      "id": "5",
      "links": [
        {
          "href": "http://192.168.82.222:8774/v2/9c53a566cb3443ab910cf0daebca90c4/flavors/5",
          "rel": "self"
        },
        {
          "href": "http://192.168.82.222:8774/9c53a566cb3443ab910cf0daebca90c4/flavors/5",
          "rel": "bookmark"
        }
      ],
      "name": "m1.xlarge"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
