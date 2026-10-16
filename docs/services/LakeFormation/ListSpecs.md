# ListSpecs

查询规格列表

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/specs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    单次查询个数
  --offset
    optional    integer    query    偏移量
  --spec_code
    optional    string    query    规格编码
```

## 请求示例

```bash
hcloud LakeFormation ListSpecs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  spec_codes.[N].spec_code
    string    规格编码。lakeformation.unit.basic.qps：每秒查询率（QPS）产品
  spec_codes.[N].resource_type
    string    资源编码
  spec_codes.[N].stride
    integer    步长
  spec_codes.[N].unit
    string    单位
  spec_codes.[N].min_stride_num
    integer    最小步数
  spec_codes.[N].max_stride_num
    integer    最大步数
  spec_codes.[N].usage_measure_id
    integer    使用量单位标识
  spec_codes.[N].usage_factor
    string    使用量因子
  spec_codes.[N].usage_value
    integer    使用量，包含免费额度和单位额度，例如api调用次数，单位是次，前100万次调用免费，计费标准是5元每100万次，这里返回200万，元数据个数，单位是万个，前100万个免费，计费标准是5元每10万个，这里返回110
  spec_codes.[N].free_usage_value
    integer    免费使用额度，例如api调用次数，单位是次，前100万次调用免费，这里返回100万，元数据个数，单位是万个，前100万个免费，这里返回100
  spec_codes.[N].stride_num_whitelist.[N]
    array<integer>    步数白名单，返回时，步数必须是白名单中的值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "spec_codes": [
    {
      "max_stride_num": 100,
      "min_stride_num": 1,
      "resource_type": "hws.resource.type.lakeformation.metadata",
      "spec_code": "hws.resource.type.lakeformation.qps",
      "stride": 2000,
      "stride_num_whitelist": [
        1,
        2
      ],
      "unit": "qps",
      "usage_factor": "Duration",
      "usage_measure_id": 6
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": "403",
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
