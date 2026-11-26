# connectCoreV1PostNamespacedPodExec

This API is used to run commands in a container.

- Service: CCI (CCI)
- API Version: v1
- Request: `POST /api/v1/namespaces/{{namespace}}/pods/{{name}}/exec`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    path    name of the PodExecOptions
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --command
    optional    string    query    Command is the remote command to execute. argv array. Not executedwithin a shell.
  --container
    optional    string    query    Container in which to execute the command. Defaults to only containerif there is only one container in the pod.
  --stderr
    optional    boolean    query    Redirect the standard error stream of the pod for this call. Defaultsto true.
  --stdin
    optional    boolean    query    Redirect the standard input stream of the pod for this call. Defaultsto false.
  --stdout
    optional    boolean    query    Redirect the standard output stream of the pod for this call. Defaultsto true.
  --tty
    optional    boolean    query    TTY if true indicates that a tty will be allocated for the execcall. Defaults to false.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI connectCoreV1PostNamespacedPodExec/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI connectCoreV1PostNamespacedPodExec/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "name": "value",
    "namespace": "value"
  },
  "query": {
    "command": "value",
    "container": "value",
    "stderr": true,
    "stdin": true,
    "stdout": true,
    "tty": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCI connectCoreV1PostNamespacedPodExec/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
