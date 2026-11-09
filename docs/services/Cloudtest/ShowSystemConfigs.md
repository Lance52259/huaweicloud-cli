# ShowSystemConfigs

根据入参动态查询系统配置中的信息

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/system-config/find-all`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --params.id
    optional    string    body    配置项主键
  --params.key
    optional    string    body    系统配置名称
  --params.project_id
    optional    string    body    项目ID
  --params.region_id
    optional    string    body    region_id
  --params.remark
    optional    string    body    描述
  --params.update_name
    optional    string    body    更新人名称
  --params.update_num
    optional    string    body    更新人编号
  --params.update_time
    optional    string    body    更新时间
  --params.value
    optional    string    body    系统配置状态
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowSystemConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowSystemConfigs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "params": {
      "id": "string",
      "key": "string",
      "project_id": "string",
      "region_id": "string",
      "remark": "string",
      "update_name": "string",
      "update_num": "string",
      "update_time": "string",
      "value": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ShowSystemConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    接口调用失败错误码
  data.[N].id
    string    配置项主键
  data.[N].key
    string    系统配置名称
  data.[N].value
    string    系统配置状态
  data.[N].remark
    string    描述
  data.[N].region_id
    string    region_id
  data.[N].project_id
    string    项目ID
  data.[N].update_time
    string    更新时间
  data.[N].update_name
    string    更新人名称
  data.[N].update_num
    string    更新人编号
  message
    string    接口调用错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"code\": \"success\",\n  \"data\": [\n    {\n      \"id\": \"ae3b4faf12f84ba1aa1c1fa372ec3dfd\",\n      \"key\": \"generateCaseStepByStep\",\n      \"value\": \"0\",\n      \"remark\": null,\n      \"region_id\": \"cn-north-7\",\n      \"project_id\": \"fb07002bf4ae4317a855b590a86a52e0\",\n      \"update_time\": \"2024/06/07 10:50:21 GMT+08:00\",\n      \"update_name\": \"devcloud_testman_lwx613414_01\",\n      \"update_num\": \"e8ad9e7478c94f4eaf90d5a379af9cb1\"\n    }\n  ],\n  \"message\": null\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "data": [
    {
      "id": "string",
      "key": "string",
      "project_id": "string",
      "region_id": "string",
      "remark": "string",
      "update_name": "string",
      "update_num": "string",
      "update_time": "string",
      "value": "string"
    }
  ],
  "message": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "data": [
    {
      "id": "string",
      "key": "string",
      "project_id": "string",
      "region_id": "string",
      "remark": "string",
      "update_name": "string",
      "update_num": "string",
      "update_time": "string",
      "value": "string"
    }
  ],
  "message": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "data": [
    {
      "id": "string",
      "key": "string",
      "project_id": "string",
      "region_id": "string",
      "remark": "string",
      "update_name": "string",
      "update_num": "string",
      "update_time": "string",
      "value": "string"
    }
  ],
  "message": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "data": [
    {
      "id": "string",
      "key": "string",
      "project_id": "string",
      "region_id": "string",
      "remark": "string",
      "update_name": "string",
      "update_num": "string",
      "update_time": "string",
      "value": "string"
    }
  ],
  "message": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
