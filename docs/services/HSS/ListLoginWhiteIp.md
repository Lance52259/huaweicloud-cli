# ListLoginWhiteIp

查询SSH登录IP白名单列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/setting/login-white-ip`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --white_ip
    optional    string    query    白名单IP/IP网段，IP网段由IP地址和掩码组成，以‘/’连接。
```

## 请求示例

```bash
hcloud HSS ListLoginWhiteIp --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    SSH登录IP白名单总数
  data_list.[N].enabled
    boolean    白名单启用状态，包含如下：
      - true：已启用
      - false：已禁用
  data_list.[N].white_ip
    string    白名单IP或IP网段，IP网段由IP地址和掩码组成，以‘/’连接。
  data_list.[N].total_num
    integer    服务器ID总数
  data_list.[N].host_id_list.[N]
    array<string>    服务器ID列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "enabled": true,
      "host_id_list": [
        "81***56f-6264-4d3f-9c81-be8e93****ce6"
      ],
      "total_num": 1,
      "white_ip": "192.78.***.0/255.255.255.0"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
