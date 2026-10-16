# ShowBuildRecordBuildScript

获取构建记录的构建脚本

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/record/{{record_id}}/build-script`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --record_id
    required    string    path    记录ID,36位数字、小写字母、'-'组组合。
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowBuildRecordBuildScript --cli-profile=profileName --record_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    构建脚本
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": "---\nversion: \"2.0\"\ntimeout:\n  limit: 240\n  unit: \"minute\"\ndevcloud_metadata:\n  label: \"docker\"\n  imageRegex:\n  - \".*/codeci/((?!dotnetframework|msbuild|dotnetcore|shell).)*$\"\n  buildType: \"linux\"\n  jobName: \"testJobName\"\n  jobId: \"6d8522e0799b4d678d08ac22210b0aff\"\n  serviceType: \"codeci\"\n  projectId: \"b4d3971c3988463b865f6f920846149e\"\nstages:\n  stage2:\n    meta:\n      uuid: \"20040\"\n      displayName: \"Code CheckOut\"\n    env:\n      dockerImage: \"swr.cn-north-7.myhuaweicloud.com/codeci/shell:shell4.2.46-git2.23-zip-1.1.0\"\n      dockerArgs: \"-v /etc/localtime:/etc/localtime:ro -v /devcloud/cache/config_backup.json:/home/slave/.config/config_backup.json:ro\\\n        \\ -e LC_ALL=en_US.utf8 -e LANGUAGE=en_US.utf8  --memory=6144M --cpus=2 \"\n      dockerImageBackup: \"swr.cn-north-6.myhuaweicloud.com/codeci/shell:shell4.2.46-git2.23-zip-1.1.0\"\n      extraDockerImage: \"swr.cn-north-7.myhuaweicloud.com/codeci/shell:shell4.2.46-git2.23-zip-1.1.0\"\n      extraDockerArgs: \"-v /etc/localtime:/etc/localtime:ro -v /devcloud/cache/config_backup.json:/home/slave/.config/config_backup.json:ro\\\n        \\ -e LC_ALL=en_US.utf8 -e LANGUAGE=en_US.utf8  --memory=6144M --cpus=2 \"\n      extraDockerImageBackup: \"swr.cn-north-6.myhuaweicloud.com/codeci/shell:shell4.2.46-git2.23-zip-1.1.0\"\n      language: \"zh-cn\"\n    tasks:\n    - external_pre_checkout:\n        openPlatFormUrl: \"https://devcloud-backend.cn-north-7.myhuaweicloud.com:7632/wukong\"\n        openPlatformProxy: \"\"\n        domainName: \"testUser\"\n        codehubAdapterAddress: \"https://devcloud-backend.cn-north-208.myhuaweicloud.com:7503\"\n        userName: \"testUser\"\n        scm:\n          url: \"git@codehub.devcloud.cn-north-7.ulanqab.huawei.com:b4d3971c3988463b865f6f920846149e/aaa/Unit.git\"\n          branch: \"master\"\n          branchRegex: \"\"\n          branchRegexMessage: \"\"\n          isAutoBuild: false\n          repoID: \"2111898074\"\n          repoExist: true\n          disableSubmodules: true\n          scmType: \"codehub\"\n          buildType: \"branch\"\n          checkoutName: \"master\"\n          depth: \"1\"\n          groupName: \"b4d3971c3988463b865f6f920846149e/aaa\"\n          repoName: \"Unit\"\n          webUrl: \"https://devcloud.cn-north-7.ulanqab.huawei.com/codehub/2111898074/home\"\n        userId: \"ae22fd035f354cfa8d82a3f1c8940446\"\n        domainId: \"60021bab32fd450aa2cb89226f425e06\"\n        opensourceUrl: \"https://opensource.cn-north-7.myhuaweicloud.com:8447\"\n    preCondition: \"SUCCESS\"\n",
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
