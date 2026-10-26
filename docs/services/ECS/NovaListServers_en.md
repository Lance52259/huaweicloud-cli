# NovaListServers

This API is used to query ECSs.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --changes-since
    optional    string    query    Specifies the timestamp of the last ECS status update, which is used to filter out the ECSs with statuses updated later than the timestamp.The format must comply with ISO 8601 in the format of CCYY-MM-DDThh:mm:ss+/-hh:mm, for example, 2018-01-17T03:03:32Z.
  --flavor
    optional    string    query    Specifies the ECS type ID, which is fuzzy matched.
  --host
    optional    string    query    host name
  --image
    optional    string    query    Specifies the image ID.
    
    When image is used as a filter criterion, other filter criteria and paging criteria are not supported. If both the image and other filter criteria are specified, the image filter criterion is used. If the query criteria do not contain the image filter criterion, API functions are not restricted.
  --ip
    optional    string    query    Indicates the filtering result for IPv4 addresses, which are fuzzy matched.
  --limit
    optional    integer    query    Specifies the upper limit on the number of returned results.
    
    The default value on each page is 25, and the information of a maximum of 1000 ECSs is displayed on each page.
  --marker
    optional    string    query    Specifies the ECS ID to which the marker points. The query will start from its next ID.
  --name
    optional    string    query    Specifies the ECS name, which is fuzzy matched.
  --not-tags
    optional    string    query    Queries ECSs with tags not containing the specified value. The value is the tag key.
    
    > NOTE：
    > 
    > Tag functions have been upgraded on the public cloud. If the tags added before the function upgrade are in the format of 'Key.Value', query tags using 'Key'.
    For example, an existing tag is a.b. After the tag function upgrade, query the tag using 'not-tags=a'.
  --reservation_id
    optional    string    query    Specifies the ID returned when ECSs are created in a batch. This parameter is used to query ECSs created in a batch.
  --sort_key
    optional    string    query    Sorts query results by ECS attribute. The default sorting order is the reverse order of created_at.
  --status
    optional    string    query    Specifies the ECS status.
    
    Options： ACTIVE， BUILD，DELETED，ERROR，HARD_REBOOT，MIGRATING，REBOOT，RESIZE，REVERT_RESIZE，SHELVED，SHELVED_OFFLOADED，SHUTOFF，UNKNOWN，VERIFY_RESIZE
    In microversion 2.37, the system will return an empty list for the status field out of the preceding options. In microversion 2.38 and later, the system will return error 400.
    
    For details, see [ECS Statuses](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_08_0002.html)
  --tags
    optional    string    query    Queries ECSs with tags containing the specified value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS NovaListServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS NovaListServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "changes-since": "value",
    "flavor": "value",
    "host": "value",
    "image": "value",
    "ip": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "not-tags": "value",
    "reservation_id": "value",
    "sort_key": "value",
    "status": "value",
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS NovaListServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  servers.[N].name
    string    Specifies the ECS name.
  servers.[N].id
    string    Specifies an ECS uniquely.
  servers.[N].links.[N].href
    string    Specifies the links of the corresponding resources.
  servers.[N].links.[N].rel
    string    self: A self link contains a versioned link to the resource. Use these links when the link is followed immediately.
    bookmark: A bookmark link provides a permanent link to a resource that is appropriate for long term storage.
    alternate: An alternate link can contain an alternate representation of the resource. For example, an OpenStack Compute image might have an alternate representation in the OpenStack Image service.
  servers_links.[N].href
    string    Provides the corresponding shortcut link.
  servers_links.[N].rel
    string    Specifies the shortcut link marker name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "servers": [
    {
      "id": "616fb98f-46ca-475e-917e-2563e5a8cd19",
      "links": [
        {
          "href": "http://openstack.example.com/v2/openstack/servers/616fb98f-46ca-475e-917e-2563e5a8cd19",
          "rel": "self"
        },
        {
          "href": "http://openstack.example.com/openstack/servers/616fb98f-46ca-475e-917e-2563e5a8cd19",
          "rel": "bookmark"
        }
      ],
      "name": "new-server-test"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
