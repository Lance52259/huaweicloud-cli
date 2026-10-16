# ListBatchTaskFiles

应用服务器可调用此接口查询批量任务文件列表。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/batchtask-files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
```

## 请求示例

```bash
hcloud IoTDA ListBatchTaskFiles --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  files.[N].file_id
    string    上传的批量任务文件ID，由平台自动生成。
  files.[N].file_name
    string    上传的批量任务文件名称。
  files.[N].upload_time
    string    在物联网平台上传文件的时间。格式：yyyyMMdd'T'HHmmss'Z'，如20151212T121212Z。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "files": [
    {
      "file_id": "0c3c77dd-42a2-4309-9e10-da2e8bf64ac3",
      "file_name": "BatchCreateDevices_test01.xlsx",
      "upload_time": "20200617T081608Z"
    },
    {
      "file_id": "9c338eba-b162-4005-98ea-ff34a13c70da",
      "file_name": "BatchCreateDevices_test02.xlsx",
      "upload_time": "20200617T081620Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
