# BatchImportCloudPhoneData

批量恢复数据到云手机中。该接口为异步接口。[接口调用前请先确保已完成CPH服务操作OBS桶的委托授权。委托CPH操作OBS桶请参见[委托CPH操作OBS桶](https://support.huaweicloud.com/bestpractice-cph/cph_bp_0050.html)。](tag:hws)

高版本手机导出的数据无法在低版本手机内恢复。低版本手机导出的数据可以在高版本手机内恢复，但可能会在极少数场景下有不兼容的风险。因此推荐您在同版本手机间进行导出与恢复。

手机在运行状态会有数据缓存，直接运行恢复的文件可能带来访问失败、应用崩溃等现象，建议在还原成功后重启手机，以保证云手机稳定运行。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-phone/phones/batch-restore`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --restore_infos.[N].bucket_name
    required    string    body    导出数据存储的OBS桶名。
    合法的OBS桶名，3-63个字符，只能由小写字母、数字、中划线（-）和小数点（.）组成。
  --restore_infos.[N].object_path
    required    string    body    导出数据存储的OBS路径名。
    符合OBS的路径名规范，最大长度1024字符。
  --restore_infos.[N].phone_id
    required    string    body    云手机ID。
```

## 请求示例

```bash
hcloud CPH BatchImportCloudPhoneData --cli-profile=profileName --project_id=value --restore_infos.[N].bucket_name=value --restore_infos.[N].object_path=value --restore_infos.[N].phone_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  jobs.[N].phone_id
    string    云手机的唯一标识ID，云手机相关任务包含此字段。
  jobs.[N].job_id
    string    任务的唯一标识。
  jobs.[N].error_code
    string    错误码。
  jobs.[N].error_msg
    string    错误说明。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "job_id": "1564567b8bab40f34711234cb80d0123",
      "phone_id": "1234567b8bab40ffb711234cb80d0234"
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
