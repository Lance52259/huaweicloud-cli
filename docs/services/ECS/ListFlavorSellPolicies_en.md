# ListFlavorSellPolicies

This API is used to query flavor sales policies..

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/cloudservers/flavor-sell-policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone_id
    optional    string    query    indicates the reserved instance.
  --flavor_id
    optional    string    query    Specifies the flavor ID of the ECS
  --interruption_policy
    optional    string    query    Specifies the interruption policy.
    
    Specifies the interruption policy.
    
    - immediate：Resources are released immediately.
    - delay：The release of resources is delayed.
  --largest_spot_duration_count
    optional    integer    query    Queries the policy of a spot ECS with the number of durations equal to the configured value.
  --largest_spot_duration_count_gt
    optional    integer    query    Queries the policy of a spot ECS with the number of durations greater than the configured value.
  --limit
    optional    integer    query    Specifies the maximum number of policies that can be displayed per page. The default value is 1000.
  --longest_spot_duration_hours
    optional    integer    query    Queries the policy of a spot ECS with the number of durations greater than the configured value.
  --longest_spot_duration_hours_gt
    optional    integer    query    Queries the policy of a spot ECS whose predefined duration is greater than the configured value.
  --marker
    optional    string    query    Specifies the ID of the last flavor on each page as the paging marker.
  --sell_mode
    optional    string    query    Specifies the billing mode.
    
    Options:
    
    - postPaid： indicates the pay-per-use billing mode.
    - prePaid：indicates the yearly/monthly billing mode.
    - spot：indicates the spot pricing billing mode.
    - ri：indicates the reserved instance.
  --sell_status
    optional    string    query    Specifies the sales status of the ECS system flavor.
    
    Options:
    
    - available：indicates that the flavor is available.
    - sellout：indicates that the flavor has been sold out.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS ListFlavorSellPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS ListFlavorSellPolicies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone_id": "value",
    "flavor_id": "value",
    "interruption_policy": "value",
    "largest_spot_duration_count": 1,
    "largest_spot_duration_count_gt": 1,
    "limit": 1,
    "longest_spot_duration_hours": 1,
    "longest_spot_duration_hours_gt": 1,
    "marker": "value",
    "sell_mode": "value",
    "sell_status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS ListFlavorSellPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Specifies the number of ECS flavor sales policies.
  sell_policies.[N].id
    integer    Specifies the ID of ECS flavor.
  sell_policies.[N].flavor_id
    string    Specifies the ECS flavor ID.
  sell_policies.[N].sell_status
    string    Specifies the sales status of the ECS flavor.
    
    sellout： indicates that the flavor has been sold out.
    available：indicates that the flavor is available.
  sell_policies.[N].availability_zone_id
    string    Specifies the AZ of the ECS flavor.
  sell_policies.[N].sell_mode
    string    Specifies the billing mode of the ECS flavor.
    
    - postPaid：indicates the pay-per-use billing mode.
    - prePaid：indicates the yearly/monthly billing mode.
    - spot：indicates the spot pricing billing mode.
    - ri：indicates the reserved instance.
  sell_policies.[N].spot_options.longest_spot_duration_hours
    integer    Specifies the predefined duration of the spot ECS.
  sell_policies.[N].spot_options.largest_spot_duration_count
    integer    Specifies the number of durations.
  sell_policies.[N].spot_options.interruption_policy
    string    Specifies the interruption policy of the spot ECS.
    
    - immediate：Resources are released immediately.
    - delay：The release of resources is delayed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "examples": {
    "application/json": {
      "count": 1,
      "sell_policies": {
        "availability_zone_id": "az1-dc1",
        "flavor_id": "s3.small.1",
        "id": 1,
        "sell_mode": "postPaid",
        "spot_options": {
          "interruption_policy": "interruption_policy",
          "largest_spot_duration_count": 2,
          "longest_spot_duration_hours": 1
        }
      }
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
