# ListTimeZones

获取时区配置。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/common/timezones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --time_zone_name
    optional    string    query    按照时区name过滤。
```

## 请求示例

```bash
hcloud Workspace ListTimeZones --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  time_zones.[N].time_zone_desc
    string    时区描述。
  time_zones.[N].time_zone
    string    时区偏移量。
  time_zones.[N].time_zone_name
    string    时区地名。
  time_zones.[N].time_zone_desc_us
    string    时区英文描述。
  time_zones.[N].time_zone_desc_cn
    string    时区中文描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "time_zones": [
    {
      "time_zone": "GMT+08:00",
      "time_zone_desc": "(GMT+08:00) Beijing, Chongqing, Hong Kong, Urumqi, Taipei",
      "time_zone_desc_cn": "(GMT+08:00) 北京, 重庆, 香港特别行政区, 乌鲁木齐, 台北",
      "time_zone_desc_us": "(GMT+08:00) Beijing, Chongqing, Hong Kong, Urumqi, Taipei",
      "time_zone_name": "Asia/Shanghai"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
