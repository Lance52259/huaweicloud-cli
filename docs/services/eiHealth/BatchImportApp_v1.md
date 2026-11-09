# BatchImportApp

批量导入应用

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/apps/batch-import`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --import_apps.[N].destination_app_name
    required    string    body    目标应用名称 取值范围：长度为[1,56]，以大小写字母开头，允许出现中划线(-)、下划线(_)、小写字母和数字，且必须以大小写字母或数字结尾。
  --import_apps.[N].destination_app_version
    required    string    body    目标应用版本 取值范围：长度[1,24]，以小写字母或数字或大写字母开头，允许出现中划线，必须以小写字母或数字或大写字母结尾。
  --import_apps.[N].source_app_id
    required    string    body    源应用id
  --source_project_id
    required    string    body    源项目id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth BatchImportApp/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth BatchImportApp/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "import_apps": [
      {
        "destination_app_name": "dest-demo-app",
        "destination_app_version": "1.0.0",
        "source_app_id": "2b4b1836-5967-11eb-8a0d-fa163e3ddba1"
      }
    ],
    "source_project_id": "3ce0f1b0-ac10-46a5-8fa7-b16831d7d480"
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth BatchImportApp/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].source_app_id
    string    源应用id
  [N].destination_app_id
    string    目标应用id
  [N].destination_app_name
    string    目标应用名称
  [N].version
    string    应用版本
  [N].message
    string    导入结果信息，仅在导入失败时会返回
  [N].status
    string    导入结果状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "destination_app_id": "7513f7c2-eed5-4ebb-bd7d-cee85a87a338",
    "destination_app_name": "dest_app_name",
    "message": "string",
    "source_app_id": "328e5b04-f5f4-6528-3af1-a10790835f73",
    "status": "IMPORT_SUCCESS",
    "version": "1.0.0"
  }
]
```
### 成功响应示例（HTTP 207）

```json
[
  {
    "destination_app_id": "7513f7c2-eed5-4ebb-bd7d-cee85a87a338",
    "destination_app_name": "dest_app_name",
    "message": "string",
    "source_app_id": "328e5b04-f5f4-6528-3af1-a10790835f73",
    "status": "IMPORT_SUCCESS",
    "version": "1.0.0"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
