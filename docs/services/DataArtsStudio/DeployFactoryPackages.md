# DeployFactoryPackages

目前支持发布包管理中相关包的发布，支持发布多个任务包。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/factory/release-packages/deploy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间ID
  --package_ids.[N]
    required    array<string>    body    发布包ID
  --startup_mode
    optional    integer    body    发布后是否立即启动作业。取值范围为0和1，默认为1, 1：发布成功后立即启动作业 0：不立即启动
```

## 请求示例

1. 执行 `hcloud DataArtsStudio DeployFactoryPackages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio DeployFactoryPackages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "package_ids": [
      {}
    ],
    "startup_mode": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio DeployFactoryPackages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  deploy_package_details.[N].asy_subtask_num
    integer    总的异步执行的子任务个数
  deploy_package_details.[N].asy_task_id
    string    异步作业id，返回给前台轮询结果
  deploy_package_details.[N].package_id
    integer    发布包ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "deploy_package_details": [
    "string"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.0810",
  "error_msg": "Task does not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
