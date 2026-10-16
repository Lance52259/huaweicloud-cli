# ListDevices

获取基础版设备列表

- 云服务：HiLens（HiLens）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/device-manager/devices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的条目数量，取值范围1~100，默认为100
  --name
    optional    string    query    设备名称，模糊匹配，只允许中英文、数字、下划线、中划线，长度1-60
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

```bash
hcloud HiLens ListDevices/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    满足条件的设备总数
  data.[N].id
    string    设备ID
  data.[N].name
    string    设备名称
  data.[N].type
    string    设备类型
  data.[N].status
    integer    设备状态(0:离线;1:在线)
  data.[N].cpu
    integer    cpu核数
  data.[N].memory
    integer    内存大小
  data.[N].os
    string    操作系统
  data.[N].firmware_name
    string    固件名称
  data.[N].firmware_version
    string    固件版本
  data.[N].firmware_status
    integer    固件状态(1:更新中，2：更新失败，3：更新成功)
  data.[N].firmware_cause
    string    固件更新失败原因
  data.[N].path
    string    设备数据存储路径，该桶需要和当前region匹配
  data.[N].path_update_status
    integer    设备数据存储路径更新状态(0:更新成功，1：更新中)
  data.[N].path_update_cause
    string    设备数据存储路径更新失败原因
  data.[N].create_time
    integer    创建时间（时间戳）
  data.[N].update_time
    integer    更新时间（时间戳）
  data.[N].user_time
    string    IAM用户名
  data.[N].resource_spec_code
    string    计费资源码
  data.[N].cloud_service_type
    string    云服务计费类型
  data.[N].active_content
    string    激活内容
  data.[N].active_flag
    integer    激活状态(0:未激活，1：已激活且付费，2：已激活且免费，3：付费到期，4：已激活使用SN码，5：已激活30天免费，6：免费到期)
  data.[N].topic_urn
    string    关联设备的主题消息推送的URN地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
