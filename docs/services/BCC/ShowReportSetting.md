# ShowReportSetting

查询报告配置

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/report/settings/{{setting_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --setting_id
    required    string    path    报告配置ID
```

## 请求示例

```bash
hcloud BCC ShowReportSetting --cli-profile=profileName --domain_id=value --setting_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  report_setting.setting_id
    string    配置ID
  report_setting.report_count
    integer    本配置所有已经生成的报告数量，不包含已经删除的报告
  report_setting.create_time
    string    报告配置的创建时间
  report_setting.last_update_time
    string    报告配置的上一次更新时间
  report_setting.report_template_id
    string    报告关联的模板ID
  report_setting.setting_content.setting_name
    string    配置名称，取值长度为2到32个字符
  report_setting.setting_content.enabled
    boolean    是否启用,取值范围：true,false
  report_setting.setting_content.region_ids.[N]
    array<string>    参与统计的资源归属的区域列表，不设置表示全部区域，默认不设置
  report_setting.setting_content.resource_types.[N]
    array<string>    Server：云服务器
    Volume：云硬盘
    Sfs-Turbo：高性能文件系统
    Workspace：云桌面
    MySQL：云数据库RDS(MySQL)
    PostgreSQL：云数据库RDS(PostgreSQL)
    SQLServer：云数据库RDS(SQLServer)
    MariaDB：云数据库RDS(MariaDB)
    GaussDB：云数据库GaussDB
  report_setting.setting_content.time_range
    integer    参与统计的数据范围（生成报告时刻往前多少天内的数据参与统计，滚动计算），默认7天，取值范围：7到30天，详情类数据报告不受此项配置约束
  report_setting.setting_content.report_template_name
    string    报告模板名称，例如TEMPLATE.TASK
  report_setting.setting_content.frequency
    integer    生成报告的频率（每隔多少天生成一次报告），默认7天，取值范围7到30天
  report_setting.setting_content.retention_duration
    integer    报告保留天数，默认7天，取值范围7到1095天
  report_setting.setting_content.report_name_prefix
    string    报告名称的前缀，取值长度为2到32个字符
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "report_setting": {
    "create_time": "2025-03-20T09:31:45Z",
    "last_update_time": "2025-04-20T09:31:45Z",
    "report_count": 100,
    "report_template_id": "string",
    "setting_content": {
      "enabled": true,
      "frequency": 7,
      "region_ids": [
        "region-xx-4"
      ],
      "report_name_prefix": "my-report-",
      "report_template_name": "my-template-name",
      "resource_types": "[Server,Volume]",
      "retention_duration": 100,
      "setting_name": "my-setting-name",
      "time_range": 7
    },
    "setting_id": "68483ad35fff30c54c1aaaaa"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
