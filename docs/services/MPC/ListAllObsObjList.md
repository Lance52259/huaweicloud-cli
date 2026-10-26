# ListAllObsObjList

查询桶里的object。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`GET /v1.0-ext/{{project_id}}/objects`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --bucket
    required    string    query    桶名
  --prefix
    optional    string    query    查询对象前缀
  --type
    optional    string    query    查询对象文件类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MPC ListAllObsObjList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MPC ListAllObsObjList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "bucket": "value",
    "prefix": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MPC ListAllObsObjList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  objects.[N].file_name
    string    对象的key
  objects.[N].size
    integer    文件大小
  objects.[N].last_modified
    string    文件的最后修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operate_type": [
    {
      "file_name": "1080P_10s_file1.ts",
      "last_modified": 20220720170054,
      "size": 1024
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MPC.10209",
  "error_msg": "Invalid input or output OBS path."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
