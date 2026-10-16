# ExportDesignResult

根据请求导出业务数据（/export-model）时返回的uuid，获取excel导出结果。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/design/export-result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --uuid
    required    string    query    请求导出接口时返回的uuid。
```

## 请求示例

```bash
hcloud DataArtsStudio ExportDesignResult --cli-profile=profileName --project_id=value --workspace=value --uuid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.status
    string    标识本次导出的唯一值，用于查询导入结果。importing(导出中)、fail(导出失败)、success(导出成功)。
    枚举值：
      - importing: 导出中
      - fail: 导出失败
      - success: 导出成功
  data.group.id
    string    批量审批ID，ID字符串。
  data.group.tenant_id
    string    项目ID。
  data.group.group_id
    string    组ID，ID字符串。
  data.group.biz_name
    string    业务名。
  data.group.biz_id
    string    业务ID，ID字符串。
  data.group.operation_status
    string    操作结果类型枚举。RUNNING(运行中)、SUCCESS(操作成功)、FAILED(操作失败)。
    枚举值：
      - RUNNING: 运行中
      - SUCCESS: 操作成功
      - FAILED: 操作失败
  data.group.operation_type
    string    类型。
  data.group.biz_info
    string    业务详情。
  data.group.create_by
    string    创建人。
  data.group.remark
    string    remark信息。
  data.group.total
    integer    总数。
  data.group.success
    integer    操作成功个数。
  data.group.failed
    integer    操作失败个数。
  data.group.rate
    string    当前进度。
  data.group.logs
    string    日志。
  data.rate
    string    当前进度。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "group": null,
    "rate": "0",
    "status": "importing"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "data": {}
}
```
### 错误响应示例（HTTP 401）

```json
{
  "data": {}
}
```
### 错误响应示例（HTTP 403）

```json
{
  "data": {}
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
