# ListTrainingExperiments

This API is used to obtain the list of created training experiments created on ModelArts.
This API is used when you need to view the information about training experiments, such as the experiment name, description, and creation time. Before using this API, ensure that you have logged in to ModelArts and have the permission to view training experiments. After the query, the system returns the list of training experiments that meet the query criteria. If you do not have the permission to perform operations or the query criteria are invalid, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-experiments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of returned data entries.
  --offset
    optional    integer    query    Offset of a data entry.
  --order
    optional    string    query    Sorting order. This field must be used with **sort_by**.
    The default value is **desc**.
    Enums:
    - **asc**: Returned results are ranked in ascending order.
    - **desc**: Returned results are ranked in descending order.
  --sort_by
    optional    string    query    **Definition**: Sorting field. For example, if **sort_by** is set to **update_time**, items are sorted by update time.
    **Constraints**: N/A.
    **Range**:
    - **update_time**: Update time.
    - **name**: Experiment name.
    - **create_time**: Creation time.
    **Default Value**: N/A.
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListTrainingExperiments --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListTrainingExperiments --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_by": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListTrainingExperiments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**: Total number of queried training experiments.
    **Range**: N/A
  count
    integer    **Definition**: Total number of training experiments that meet the search criteria.
    **Range**: N/A
  limit
    integer    **Definition**: Maximum number of training experiments that meet the search criteria.
    **Range**: N/A
  offset
    integer    **Definition**: Query offset of all training experiments.
    **Range**: N/A
  sort_by
    string    **Definition**: Sorting dependent field of all training experiments.
    **Range**: N/A
  order
    string    **Definition**: Sorting mode of all training experiments.
    **Range**: - **asc**: ascending order. - **desc**: descending order.
  items.[N].metadata.name
    string    **Definition**: Experiment name.
    **Range**: N/A
  items.[N].metadata.description
    string    **Definition**: Description.
    **Range**: N/A
  items.[N].metadata.workspace_id
    string    **Definition**: Workspace ID.
    **Range**: N/A
  items.[N].metadata.create_time
    integer    **Definition**: Creation time.
    **Range**: N/A
  items.[N].metadata.update_time
    integer    **Definition**: Update time.
    **Range**: N/A
  items.[N].metadata.id
    string    **Definition**: Experiment ID.
    **Range**: N/A
  items.[N].statistic.job_count
    integer    **Definition**: Total number of training jobs in the current experiment.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "items": [
    {
      "metadata": {
        "create_time": 1749718901720,
        "description": "Create an experiment group when creating a training job.",
        "id": "8f583924-3e69-46f0-a18a-12de68d99295",
        "name": "autotest_experimen_w0v04g",
        "update_time": 1749718902000,
        "workspace_id": "0"
      },
      "statistic": {
        "job_count": 0
      }
    },
    {
      "metadata": {
        "create_time": 1749718899517,
        "description": "Obtain the job experiment list.",
        "id": "a2b141a8-7f76-497b-ae82-e8510c4a0168",
        "name": "autotest_experimen_121643",
        "update_time": 1749718899000,
        "workspace_id": "0"
      },
      "statistic": {
        "job_count": 1
      }
    }
  ],
  "limit": 50,
  "offset": 0,
  "order": "desc",
  "sort_by": "update_time",
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
