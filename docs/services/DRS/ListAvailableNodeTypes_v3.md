# ListAvailableNodeTypes

查询可用的Node规格。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/node-type`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --db_use_type
    required    string    query    迁移场景。
    - migration:实时迁移
    - sync:实时同步
    - cloudDataGuard:实时灾备
  --engine_type
    required    string    query    引擎类型
  --job_direction
    required    string    query    迁移方向，up：入云 ，down：出云，non-dbs：自建。
  --is_multi_write
    optional    boolean    query    是否是双主灾备
  --is_use_sellout_info
    optional    boolean    query    是否查询资源售罄情况
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS ListAvailableNodeTypes/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListAvailableNodeTypes/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "db_use_type": "value",
    "engine_type": "value",
    "is_multi_write": true,
    "is_use_sellout_info": true,
    "job_direction": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS ListAvailableNodeTypes/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  node_types.[N].node_type
    string    规格类型
  node_types.[N].is_sellout
    boolean    是否售罄
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "node_types": [
    {
      "is_sellout": false,
      "node_type": "micro"
    },
    {
      "is_sellout": false,
      "node_type": "small"
    },
    {
      "is_sellout": false,
      "node_type": "medium"
    },
    {
      "is_sellout": false,
      "node_type": "high"
    },
    {
      "is_sellout": false,
      "node_type": "xlarge"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.M00202",
  "error_msg": "The value of job_direction is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
