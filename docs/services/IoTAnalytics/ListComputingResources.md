# ListComputingResources

查询批计算资源列表。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/batch-computing-resources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --computing_resource_name
    optional    string    query    计算资源名称。
  --limit
    optional    integer    query    每页显示的最大作业个数，范围: [1, 100]。默认值：10。
  --offset
    optional    integer    query    当前偏移量，默认为0。
```

## 请求示例

```bash
hcloud IoTAnalytics ListComputingResources --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    计算资源总个数。
  computing_resources.[N].computing_resource_id
    string    计算资源ID。
  computing_resources.[N].computing_resource_name
    string    计算资源名称。
  computing_resources.[N].description
    string    计算资源描述信息。
  computing_resources.[N].owner
    string    创建计算资源的用户。
  computing_resources.[N].created_time
    string    创建计算资源的时间。时间格式为ISO日期时间格式yyyy-MM-dd'T'HH:mm:ss'Z'
  computing_resources.[N].computing_resource_type
    string    计算资源的类型,。目前支持：sql
  computing_resources.[N].cu_count
    integer    与该计算资源绑定的计算单元数。设置值当前只支持16，64，256。
  computing_resources.[N].charging_mode
    integer    计算资源的收费模式。“1”表示按照CU时收费。“2”表示按照包年包月收费。
  computing_resources.[N].resource_mode
    integer    计算资源类型。0：共享资源 1：专属资源
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "computing_resources": [
    {
      "charging_mode": 0,
      "computing_resource_id": "string",
      "computing_resource_name": "string",
      "computing_resource_type": "string",
      "created_time": "string",
      "cu_count": 0,
      "description": "string",
      "owner": "string",
      "resource_mode": 0
    }
  ],
  "count": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
