# UpdateEnv

该接口用于修改环境。

- 云服务：AOM（AOM）
- 接口版本：v3
- 请求方式：`PUT /v1/environments/{{environment_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --environment_id
    required    string    path    环境id
  --component_id
    required    string    body    环境关联组件id；id长度不能超过36位，由大小写字母、数字组成。创建环境必传，修改环境时非必选
  --env_name
    required    string    body    环境名称
  --env_type
    required    string    body    环境类型，取值：DEV、TEST、PRE、ONLINE，不区分大小写
  --os_type
    required    string    body    OS类型，取值：LINUX、WINDOWS。创建环境必传，不可修改
  --description
    optional    string    body    描述
  --region
    optional    string    body    环境关联region。创建环境必传，不可修改
  --register_type
    optional    string    body    注册类型，取值：API、SERVICE_DISCOVERY、CONSOLE，默认值：API
```

## 请求示例

1. 执行 `hcloud AOM UpdateEnv/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM UpdateEnv/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "component_id": "value",
    "description": "value",
    "env_name": "value",
    "env_type": "value",
    "os_type": "value",
    "region": "value",
    "register_type": "value"
  },
  "path": {
    "environment_id": "value"
  }
}
```

```bash
hcloud AOM UpdateEnv/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
