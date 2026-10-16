# CreateDeployTaskByTemplate

通过模板新建应用。该接口于2024年09月30日后不再维护，推荐使用新版CreateApp接口。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v2/tasks/template-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    body    项目id
  --project_name
    required    string    body    项目名称
  --task_name
    required    string    body    应用名称
  --template_id
    required    string    body    部署模板id
  --configs.[N].description
    optional    string    body    描述
  --configs.[N].limits.[N].name
    optional    string    body    枚举值可选参数
  --configs.[N].name
    optional    string    body    部署参数名称，用户可自定义
  --configs.[N].static_status
    optional    integer    body    表示是否为静态参数，值为1时不支持部署时变更参数，值为0时支持，并且也会把该参数上报流水线
  --configs.[N].task_id
    optional    string    body    部署任务id，创建应用后由系统自动生成
  --configs.[N].type
    optional    string    body    类型，如果填写name字段，则type必选,若type为空则默认为text
  --configs.[N].value
    optional    string    body    部署参数值
  --slave_cluster_id
    optional    string    body    自定义slave资源池id
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy CreateDeployTaskByTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy CreateDeployTaskByTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "configs": [
      {
        "description": "value",
        "limits": [
          {
            "name": "value"
          }
        ],
        "name": "value",
        "static_status": 1,
        "task_id": "value",
        "type": "value",
        "value": "value"
      }
    ],
    "project_id": "value",
    "project_name": "value",
    "slave_cluster_id": "value",
    "task_name": "value",
    "template_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy CreateDeployTaskByTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_name
    string    应用名称
  task_id
    string    部署任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "140ca97e701d4c4c93c59ffd5bdb32ec",
  "task_name": "Deploytest"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
