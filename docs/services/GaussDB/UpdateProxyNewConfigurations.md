# UpdateProxyNewConfigurations

修改数据库代理参数。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --proxy_id
    required    string    path    数据库代理ID，严格匹配UUID规则。
  --configurations.[N].elem_type
    required    string    body    父标签类型。
  --configurations.[N].name
    required    string    body    参数名。
  --configurations.[N].value
    required    string    body    参数值。
```

## 请求示例

1. 执行 `hcloud GaussDB UpdateProxyNewConfigurations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateProxyNewConfigurations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "configurations": [
      {
        "elem_type": "value",
        "name": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateProxyNewConfigurations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "994cb0aa-9547-4271-bfc2-08f968276744"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
