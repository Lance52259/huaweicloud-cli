# ListLogConfig

获取日志配置

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cfw/logs/configuration`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
```

## 请求示例

```bash
hcloud CFW ListLogConfig --cli-profile=profileName --project_id=value --fw_instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.fw_instance_id
    string    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  data.lts_enable
    integer    是否开启LTS，1表示是，0表示不是
  data.lts_log_group_id
    string    LTS日志分组id,可通过查询LTS（云日志服务）下查询账号下所有日志组接口获得，通过返回值中的log_groups.log_group_id（.表示各对象之间层级的区分）获得
  data.lts_attack_log_stream_id
    string    攻击日志流id,可通过查询LTS（云日志服务）下查询指定日志组下的所有日志流接口获得，通过返回值中的log_streams.log_stream_id（.表示各对象之间层级的区分）获得
  data.lts_attack_log_stream_enable
    integer    是否开启攻击日志流，1表示是，0表示不是
  data.lts_access_log_stream_id
    string    访问控制日志流id,可通过查询LTS（云日志服务）下查询指定日志组下的所有日志流接口获得，通过返回值中的log_streams.log_stream_id（.表示各对象之间层级的区分）获得
  data.lts_access_log_stream_enable
    integer    是否开启访问控制流，1表示是，0表示不是
  data.lts_flow_log_stream_id
    string    流量日志id,可通过查询LTS（云日志服务）下查询指定日志组下的所有日志流接口获得，通过返回值中的log_streams.log_stream_id（.表示各对象之间层级的区分）获得
  data.lts_flow_log_stream_enable
    integer    是否开启流量日志，1表示是，0表示不是
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "fw_instance_id": "4df2bcd1-6299-4fba-8e71-8d50ea807090",
    "lts_access_log_stream_enable": 0,
    "lts_attack_log_stream_enable": 0,
    "lts_enable": 0,
    "lts_flow_log_stream_enable": 0,
    "lts_log_group_id": "d783ce42-7f56-4c2d-9a96-b1043d016f5a"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
