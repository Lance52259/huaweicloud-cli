# DeregisterScenes2

取消订阅scenes场景应用分析能力，取消订阅后对应scene下的application业务面API将不能使用。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/graphs/{{graph_id}}/scenes/unregister`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --scenes.[N].applications.[N]
    optional    array<string>    body    要取消订阅的application 名字列表(当前不支持)。
  --scenes.[N].name
    optional    string    body    场景名。
```

## 请求示例

1. 执行 `hcloud GES DeregisterScenes2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GES DeregisterScenes2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "scenes": [
      {
        "applications": [
          {}
        ],
        "name": "value"
      }
    ]
  },
  "path": {
    "graph_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GES DeregisterScenes2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success.[N]
    array<string>    取消订阅成功的SceneApplication。
  failure.[N]
    array<string>    取消订阅失败的SceneApplication。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failure": [
    "xxx"
  ],
  "success": [
    "testCase"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.8402",
  "error_msg": "graph [demo] is not found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
