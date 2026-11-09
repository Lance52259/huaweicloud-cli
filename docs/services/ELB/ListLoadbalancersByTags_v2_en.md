# ListLoadbalancersByTags

This API is used to query load balancers by tag.

- Service: ELB (ELB)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/loadbalancers/resource_instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Specifies the operation to perform. Values: + **filter** indicates querying data in pagination mode. + **count** indicates the total number of returned records that meet the query criteria.
  --limit
    optional    integer    body    Specifies the page size.
  --matches.[N].key
    optional    string    body    Specifies the tag key. Currently, only **resource_name** is supported. Specifies the name of the matched instances.
  --matches.[N].value
    optional    string    body    Specifies the tag value. It can contain a maximum of 255 Unicode characters. If **key** is set to **resource_name**, this parameter indicates the name of the instance to be matched.
  --offset
    optional    integer    body    Specifies where pagination starts.
  --tags.[N].key
    optional    string    body    Specifies the tag key. A key can contain a maximum of 127 Unicode characters.
  --tags.[N].values.[N]
    optional    array<string>    body    Specifies tag values. Each tag value can contain a maximum of 255 Unicode characters. The values are in the OR relationship.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListLoadbalancersByTags/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListLoadbalancersByTags/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "limit": 0,
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "offset": 0,
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListLoadbalancersByTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Specifies the total number of records. If **resources** is left blank, this parameter indicates the number of load balancers whose names are the value specified in **matches**. If **resources** is not left blank, this parameter indicates the number of load balancers that match the value specified in **tags**.
  resources.[N].resource_id
    string    Specifies the resource ID.
  resources.[N].resource_name
    string    Specifies the resource name.
  resources.[N].resource_detail
    string    Specifies the resource details.
  resources.[N].tags.[N].key
    string    Specifies the tag key. A key can contain a maximum of 36 Unicode characters. **key** must be specified.
    This parameter is not verified in the search process.
    It cannot contain asterisks (*), angle brackets (< and >), backslashes (\), equal signs (=), commas (,), vertical bars (|), or slashes (/).
  resources.[N].tags.[N].value
    string    Specifies the tag values. Each value can contain a maximum of 255 Unicode characters. If **values** is an empty list, it indicates **any_value**. All values of a tag key are in the OR relationship. It cannot contain asterisks (*), angle brackets (< and >), backslashes (\), equal signs (=), commas (,), vertical bars (|), or slashes (/).
  resources.[N].super_resource_id
    string    Specifies the parent resource ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": "my lb",
      "resource_id": "01922d0b-23f1-42e0-b081-fdf75a607e87",
      "resource_name": "elb_localtest1",
      "tags": [
        {
          "key": "tag11",
          "value": "v11"
        },
        {
          "key": "tag1",
          "value": "v1"
        },
        {
          "key": "tag22",
          "value": "v22"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
