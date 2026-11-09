# UploadFromObs2

从OBS导入元数据。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/graphs/metadata/upload-from-obs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --metadata_path
    required    string    body    元数据存储地址。
  --name
    required    string    body    元数据的名字。
  --description
    optional    string    body    对元数据的描述。
  --encryption.enable
    optional    boolean    body    是否启动加密特性。
  --encryption.master_key_id
    optional    string    body    对应的project下，华为云数据加密服务创建的用户主密钥ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GES UploadFromObs2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GES UploadFromObs2/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "encryption": {
      "enable": true,
      "master_key_id": "string"
    },
    "metadata_path": "string",
    "name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GES UploadFromObs2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    元数据的id。
  name
    string    元数据的名字。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "d30d2e94-f2ee-4344-af49-eb27fd002eea",
  "name": "test_schema"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.2067",
  "error_msg": "test_schema The name already exists."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
