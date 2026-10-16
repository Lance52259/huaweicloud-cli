# ChangeServerPowerState

修改物理服务器电源状态，此接口为异步接口，电源状态修改成功与否需要根据查询物理服务器信息获得

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/physicalservers/power-state`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    电源操作
  --server_id_set.[N]
    optional    array<string>    body    UUID（Universally Unique Identifier）是一个 128 位的数字，通常以 32 个十六进制数字的形式表示，分为 5 组，用连字符分隔。具体格式如下：
    
    xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    其中：
    
    每个 x 是一个十六进制数字（0-9 或 a-f）。
    5 组的长度分别是：8 位、4 位、4 位、4 位 和 12 位。
    为了匹配这种格式的 UUID，可以使用以下正则表达式：
    
    regex
    ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$
```

## 请求示例

1. 执行 `hcloud CloudDC ChangeServerPowerState --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudDC ChangeServerPowerState --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "server_id_set": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CloudDC ChangeServerPowerState --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  physical_servers.[N].id
    string    UUID（Universally Unique Identifier）是一个 128 位的数字，通常以 32 个十六进制数字的形式表示，分为 5 组，用连字符分隔。具体格式如下：
    
    xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    其中：
    
    每个 x 是一个十六进制数字（0-9 或 a-f）。
    5 组的长度分别是：8 位、4 位、4 位、4 位 和 12 位。
    为了匹配这种格式的 UUID，可以使用以下正则表达式：
    
    regex
    ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
