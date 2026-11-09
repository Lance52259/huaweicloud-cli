# CreatePlan

Create a plan in a project.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v1/projects/{{project_id}}/plans`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    Plan name
  --service_id_list.[N]
    required    array<integer>    body    Case types contained in the plan. The array length is less than 10.
  --assigned_id
    optional    string    body    Processor ID. If this parameter is left blank, the current user is used by default.
  --plan_cycle.end_date
    optional    string    body    End time of a plan, which must be UTC time. Example, 2020-03-31
  --plan_cycle.start_date
    optional    string    body    Start time of a plan, which must be UTC time. Example, 3/4/2020
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest CreatePlan --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest CreatePlan --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "assigned_id": "efdb403066474ab08836b9eeaaa23bca",
    "name": "This is a test plan name.",
    "plan_cycle": {
      "end_date": "2020-03-31",
      "start_date": "2020-03-04"
    },
    "service_id_list": [
      {}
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
hcloud Cloudtest CreatePlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  plan_id
    string    Plan ID returned after the API is called successfully
  error_code
    string    Error code displayed after an API fails to be called
  error_msg
    string    Error message displayed after an API fails to be called
```

## Output Examples

### Successful response example (HTTP 201)

```json
"{\n  \"plan_id\": \"b66aab5469cc4ab39b0dda8e644a42a4\",\n  \"error_code\": \"CLOUDTEST.00000001\",\n  \"error_msg\": \"Error message displayed after an API fails to be called\"\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
