# ShowInstanceParam

查询DDM指定实例的参数详情。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/configurations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语种，默认中文。中文:zh-cn;英文:en-us
  --instance_id
    required    string    path    DDM实例ID
  --limit
    optional    integer    query    分页参数：每页多少条 [大于0且小于等于128]。默认值是128。
  --offset
    optional    integer    query    分页参数：起始值 [大于等于0] 。默认值是0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DDM ShowInstanceParam --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ShowInstanceParam --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DDM ShowInstanceParam --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    参数组id。
  name
    string    参数组名称。
  description
    string    参数组描述。
  updated
    string    DDM参数最后更新时间。
  configuration_parameter.[N].name
    string    参数名称。
  configuration_parameter.[N].value
    string    参数值。
  configuration_parameter.[N].need_restart
    string    是否需要重启实例。
  configuration_parameter.[N].read_only
    string    参数是否只读。
  configuration_parameter.[N].value_range
    string    参数取值范围。
  configuration_parameter.[N].data_type
    string    参数类型。
  configuration_parameter.[N].description
    string    参数描述。
  offset
    integer    分页参数: 起始值。
  limit
    integer    分页参数：每页多少条。
  total
    integer    集合总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configuration_parameter": [
    {
      "data_type": "integer",
      "description": "Maximum size of the temporary table.",
      "name": "temp_table_size_limit",
      "need_restart": "0",
      "read_only": "0",
      "value": "1000000",
      "value_range": "500000-2000000000"
    }
  ],
  "description": "ParamGroup for instance",
  "id": "08142a7de30d40549f04fe4757c6660cpr09",
  "limit": "128",
  "name": "ddm_69873de2-072",
  "offset": "0",
  "total": 22,
  "updated": "2021-11-09 03:26:52"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
