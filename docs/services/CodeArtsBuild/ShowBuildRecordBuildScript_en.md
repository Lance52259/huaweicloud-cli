# ShowBuildRecordBuildScript

Obtaining the Build Script of a Build Record

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/record/{{record_id}}/build-script`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --record_id
    required    string    path    Record ID, consisting of 36 digits, lowercase letters, and a combination of '-' groups.
```

## Examples

```bash
hcloud CodeArtsBuild ShowBuildRecordBuildScript --cli-profile=profileName --record_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Build script.
  error
    string    Returned error message.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": "---\nversion: \"2.0\"\ntimeout:\n  limit: 240\n  unit: \"minute\"\ndevcloud_metadata:\n  label: \"docker\"\n  imageRegex:\n  - \".*/codeci/((?!dotnetframework|msbuild|dotnetcore|shell).)*$\"\n  buildType: \"linux\"\n  jobName: \"testJobName\"\n  jobId: \"6d8522e0799b4d678d08ac22210b0aff\"\n  serviceType: \"codeci\"\n  projectId: \"b4d3971c3988463b865f6f920846149e\"\nstages:\n  stage2:\n    meta:\n      uuid: \"20040\"\n      displayName: \"Code CheckOut\"\n    env:\n      dockerImage: \"swr.cn-north-7.myhuaweicloud.com/codeci/shell:shell4.2.46-git2.23-zip-1.1.0\"\n      dockerArgs: \"-v /etc/localtime:/etc/localtime:ro -v /devcloud/cache/config_backup.json:/home/slave/.config/config_backup.json:ro\\\n        \\ -e LC_ALL=en_US.utf8 -e LANGUAGE=en_US.utf8  --memory=6144M --cpus=2 \"\n      dockerImageBackup: \"swr.cn-north-6.myhuaweicloud.com/codeci/shell:shell4.2.46-git2.23-zip-1.1.0\"\n      extraDockerImage: \"swr.cn-north-7.myhuaweicloud.com/codeci/shell:shell4.2.46-git2.23-zip-1.1.0\"\n      extraDockerArgs: \"-v /etc/localtime:/etc/localtime:ro -v /devcloud/cache/config_backup.json:/home/slave/.config/config_backup.json:ro\\\n        \\ -e LC_ALL=en_US.utf8 -e LANGUAGE=en_US.utf8  --memory=6144M --cpus=2 \"\n      extraDockerImageBackup: \"swr.cn-north-6.myhuaweicloud.com/codeci/shell:shell4.2.46-git2.23-zip-1.1.0\"\n      language: \"zh-cn\"\n    tasks:\n    - external_pre_checkout:\n        openPlatFormUrl: \"https://devcloud-backend.cn-north-7.myhuaweicloud.com:7632/wukong\"\n        openPlatformProxy: \"\"\n        domainName: \"testUser\"\n        codehubAdapterAddress: \"https://devcloud-backend.cn-north-208.myhuaweicloud.com:7503\"\n        userName: \"testUser\"\n        scm:\n          url: \"git@codehub.devcloud.cn-north-7.ulanqab.huawei.com:b4d3971c3988463b865f6f920846149e/aaa/Unit.git\"\n          branch: \"master\"\n          branchRegex: \"\"\n          branchRegexMessage: \"\"\n          isAutoBuild: false\n          repoID: \"2111898074\"\n          repoExist: true\n          disableSubmodules: true\n          scmType: \"codehub\"\n          buildType: \"branch\"\n          checkoutName: \"master\"\n          depth: \"1\"\n          groupName: \"b4d3971c3988463b865f6f920846149e/aaa\"\n          repoName: \"Unit\"\n          webUrl: \"https://devcloud.cn-north-7.ulanqab.huawei.com/codehub/2111898074/home\"\n        userId: \"ae22fd035f354cfa8d82a3f1c8940446\"\n        domainId: \"60021bab32fd450aa2cb89226f425e06\"\n        opensourceUrl: \"https://opensource.cn-north-7.myhuaweicloud.com:8447\"\n    preCondition: \"SUCCESS\"\n",
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
