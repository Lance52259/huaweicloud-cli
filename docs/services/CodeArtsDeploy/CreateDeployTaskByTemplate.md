# CreateDeployTaskByTemplate

通过模板新建应用。该接口于2024年09月30日后不再维护，推荐使用新版CreateApp接口。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v2/tasks/template-task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy CreateDeployTaskByTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy CreateDeployTaskByTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "configs": [
      {
        "description": "服务名称",
        "limits": [
          {
            "name": "string"
          }
        ],
        "name": "serviceName",
        "static_status": 1,
        "task_id": "6ea272d3a0004397adf2f702ceffc6c0",
        "type": "text",
        "value": "SpringBoot-Demo"
      }
    ],
    "project_id": "6039d4480efc4dddb178abff98719913",
    "project_name": "DeployTest",
    "slave_cluster_id": "9fee11a3722749598cd8468311e082d9",
    "task_name": "templateTest",
    "template_id": "6efb0b24e2e9489eb0e53ee12904a19e"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy CreateDeployTaskByTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
