# ShowIpsUpdateTime

获取IPS规则细节

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/ips-rule/detail`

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
hcloud CFW ShowIpsUpdateTime --cli-profile=profileName --project_id=value --fw_instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].ips_type
    integer    ips类型，0表示基础防御，1表示虚拟补丁
  data.[N].ips_version
    string    ips规则版本
  data.[N].update_time
    integer    ips更新时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "ips_type": 0,
      "ips_version": "3.0.235",
      "update_time": 1733816977000
    },
    {
      "ips_type": 1,
      "ips_version": "3.0.220",
      "update_time": 1733816960000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
