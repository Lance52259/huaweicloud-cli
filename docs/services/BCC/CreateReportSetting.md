# CreateReportSetting

创建报告配置

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/report/settings`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID
  --enabled
    required    boolean    body    是否启用,取值范围：true,false
  --frequency
    required    integer    body    生成报告的频率（每隔多少天生成一次报告），默认7天，取值范围7到30天
  --report_name_prefix
    required    string    body    报告名称的前缀，取值长度为2到32个字符
  --report_template_name
    required    string    body    报告模板名称，例如TEMPLATE.TASK
  --retention_duration
    required    integer    body    报告保留天数，默认7天，取值范围7到1095天
  --setting_name
    required    string    body    配置名称，取值长度为2到32个字符
  --time_range
    required    integer    body    参与统计的数据范围（生成报告时刻往前多少天内的数据参与统计，滚动计算），默认7天，取值范围：7到30天，详情类数据报告不受此项配置约束
  --region_ids.[N]
    optional    array<string>    body    参与统计的资源归属的区域列表，不设置表示全部区域，默认不设置
  --resource_types.[N]
    optional    array<string>    body    Server：云服务器
    Volume：云硬盘
    Sfs-Turbo：高性能文件系统
    Workspace：云桌面
    MySQL：云数据库RDS(MySQL)
    PostgreSQL：云数据库RDS(PostgreSQL)
    SQLServer：云数据库RDS(SQLServer)
    MariaDB：云数据库RDS(MariaDB)
    GaussDB：云数据库GaussDB
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BCC CreateReportSetting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC CreateReportSetting --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "enabled": true,
    "frequency": 7,
    "region_ids": [
      {}
    ],
    "report_name_prefix": "my-report-",
    "report_template_name": "my-template-name",
    "resource_types": [
      {}
    ],
    "retention_duration": 100,
    "setting_name": "my-setting-name",
    "time_range": 7
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCC CreateReportSetting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  setting_id
    string    配置ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "setting_id": "6822eb4e106c99765412c9b3"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
