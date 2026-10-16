# DeployAlgorithm

部署算法

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/algorithm/{{alg_id}}/deploy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alg_id
    required    string    path    算法ID
  --stream_count
    required    integer    body    视频流路数
  --deploy_config
    optional    object    body    服务启动参数，须按照模型的部署约束填写。类型为“Map<String, Object>”，可选填，默认为空。为确保您的数据安全，在环境变量中，请勿输入敏感信息，如明文密码
  --envs
    optional    object    body    运行服务需要的环境变量键值对。类型为“Map<String, String>”，可选填，默认为空。为确保您的数据安全，在环境变量中，请勿输入敏感信息，如明文密码
  --pool_id
    optional    string    body    资源池ID，服务状态为未部署时必填
```

## 请求示例

1. 执行 `hcloud VIAS DeployAlgorithm --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIAS DeployAlgorithm --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "deploy_config": "value",
    "envs": "value",
    "pool_id": "value",
    "stream_count": 1
  },
  "path": {
    "alg_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud VIAS DeployAlgorithm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alg_name
    string    算法名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alg_name": "入侵检测"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
