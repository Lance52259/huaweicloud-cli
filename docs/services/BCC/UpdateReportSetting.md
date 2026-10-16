# UpdateReportSetting

更新报告配置

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/report/settings/{{setting_id}}`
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
  --enabled
    required    boolean    body    是否启用,取值范围：true,false
  --report_name_prefix
    required    string    body    报告名称的前缀，取值长度为3到128个字符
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

1. 执行 `hcloud BCC UpdateReportSetting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC UpdateReportSetting --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enabled": true,
    "region_ids": [
      {}
    ],
    "report_name_prefix": "value",
    "resource_types": [
      {}
    ],
    "setting_name": "value",
    "time_range": 1
  },
  "path": {
    "domain_id": "value",
    "setting_id": "value"
  }
}
```

```bash
hcloud BCC UpdateReportSetting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"68483ad35fff30c54c1aaaaa"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
