# UploadFromObs2

从OBS导入元数据。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/graphs/metadata/upload-from-obs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud GES UploadFromObs2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GES UploadFromObs2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "encryption": {
      "enable": true,
      "master_key_id": "value"
    },
    "metadata_path": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GES UploadFromObs2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
