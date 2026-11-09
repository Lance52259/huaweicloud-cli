# UpdateAssetTree

修改资产树节点

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/asset-tree`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --params.id
    optional    string    body    资产树id
  --params.name
    optional    string    body    资产树目录名称
```

## 请求示例

```bash
hcloud Cloudtest UpdateAssetTree --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    -
  data
    object    -
  message
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"code\": \"success\",\n  \"data\": {\n    \"id\": \"1cf26548ad9b4f6cb36974a56e0b14bb\",\n    \"name\": \"手机拍照测试2222\",\n    \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n    \"create_time\": \"2024/07/25 16:54:53 GMT+08:00\",\n    \"creator_name\": \"devcloud_testman_lwx613414_01\",\n    \"creator_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n    \"update_name\": \"devcloud_testman_lwx613414_01\",\n    \"update_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\",\n    \"update_time\": \"2024/07/25 17:00:55 GMT+08:00\",\n    \"asset_id\": \"f114a8bb4ffb4a38942ada5482dba017\",\n    \"parent_id\": \"de76286b2c234352b916fe26ddc71eb9\",\n    \"factor_cnt\": 0\n  },\n  \"message\": null\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "data": {},
  "message": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "data": {},
  "message": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "data": {},
  "message": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "data": {},
  "message": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
