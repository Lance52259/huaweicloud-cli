# ModifyClusterTimezone

修改集群时区。该操作会将操作系统及数据库的时区都进行修改。
**约束限制**：
修改时区依赖集群安装的guestAgent插件，插件版本在8.3.0.202及以上支持。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters/{{cluster_id}}/timezone`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster_timezone
    optional    string    body    **参数解释**： 时区。示例值：UTC。 **约束限制**： 不涉及。 **取值范围**： ^(Etc/GMT\+11|US/Hawaii|Etc/GMT\+9|US/Alaska|US/Pacific|Etc/GMT\+8|Canada/Mountain|US/Arizona|Canada/Saskatchewan|Etc/GMT\+6|US/Central|EST|America/Bogota|Etc/GMT\+5|Canada/Atlantic|America/Cuiaba|America/Buenos_Aires|Etc/GMT\+3|Canada/Newfoundland|America/Santiago|Etc/GMT\+2|Atlantic/Cape_Verde|Europe/London|Africa/Monrovia|UTC|Europe/Belgrade|CET|MET|Europe/Amsterdam|EET|Europe/Athens|Asia/Amman|Asia/Beirut|Europe/Minsk|Africa/Nairobi|Europe/Moscow|Etc/GMT-4|Asia/Tbilisi|Asia/Kabul|Etc/GMT-5|Asia/Calcutta|Etc/GMT-6|Etc/GMT-7|PRC|Asia/Shanghai|Etc/GMT-8|Australia/Perth|Asia/Seoul|Asia/Tokyo|Australia/Darwin|Australia/Adelaide|Australia/Sydney|Australia/Brisbane|Etc/GMT-11|Pacific/Auckland|Etc/GMT-12)$ **默认取值**： 不涉及。
```

## 请求示例

```bash
hcloud DWS ModifyClusterTimezone --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    **参数解释**：
    错误码。
    **取值范围**：
    不涉及。
  error_msg
    string    **参数解释**：
    错误信息。
    **取值范围**：
    不涉及。
  job_id
    string    **参数解释**：
    任务ID，可用于查询任务进度信息。
    **取值范围**：
    null表示该接口不返回异步任务信息，其它值为异步任务的ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": null,
  "error_msg": null,
  "job_id": "2c9080d08cc99d28018ccd139e942498"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
