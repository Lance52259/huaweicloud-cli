# CreateTemp

创建事务

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    事务名称
  --project_id
    required    integer    body    所属工程id
  --temp_type
    required    integer    body    事务类型
  --contents.[N]
    optional    array<object>    body    事务脚本信息
  --description
    optional    string    body    描述信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPTS CreateTemp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPTS CreateTemp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "contents": [
      {}
    ],
    "description": "string",
    "name": "testTemp",
    "project_id": 1,
    "temp_type": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CPTS CreateTemp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  code
    string    响应码
  tempId
    integer    事务id
  message
    string    响应消息
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "success",
  "tempId": 155231
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
