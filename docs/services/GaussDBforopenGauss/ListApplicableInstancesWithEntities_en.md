# ListApplicableInstancesWithEntities

This API is used to query the instances that the current parameter template can be applied to.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v4/{{project_id}}/configurations/{{config_id}}/applicable-instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --config_id
    required    string    path    **Definition**:
    Parameter template ID.  Obtain the parameter template ID by referring to [Obtaining Parameter Templates](#EN-US_TOPIC_0000001977546618).
    **Constraints**:
    N/A
    **Range**:
    The value can contain 36 characters. Only letters and digits are allowed.
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    N/A
    **Range**:
    [1, 100]
    **Default Value**:
    100
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 0 and limit is set to 10, only the 1st to 10th data records are displayed.
    **Constraints**:
    N/A
    **Range**:
    [0,2147483647]
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListApplicableInstancesWithEntities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListApplicableInstancesWithEntities --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "config_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListApplicableInstancesWithEntities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].instance_name
    string    **Definition**:
    Instance name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].entities.[N].entity_id
    string    **Definition**:
    Instance ID or node ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].entities.[N].entity_name
    string    **Definition**:
    Instance name or node name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  total_count
    integer    **Definition**:
    Number of queried records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "entities": [
        {
          "entity_id": "b390386a29204039abb502a1c9afc16ano14",
          "entity_name": "gauss-test_root_0"
        }
      ],
      "instance_id": "1995a67680474481b3e42ac1474e32e0in14",
      "instance_name": "gauss-test"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
