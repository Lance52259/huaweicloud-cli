# ListSystemUserWhiteList

查询系统用户白名单列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/event/white-list/userlist`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    不涉及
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
  --host_id
    optional    string    query    **参数解释**:
    服务器的唯一标识ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --private_ip
    optional    string    query    **参数解释**:
    服务器私有IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --public_ip
    optional    string    query    **参数解释**:
    服务器弹性IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    IPv4格式（长度7-15位）、IPv6格式（长度15-39位）
    **默认取值**:
    无
  --system_user_name
    optional    string    query    系统用户名
```

## 请求示例

1. 执行 `hcloud HSS ListSystemUserWhiteList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListSystemUserWhiteList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "system_user_name": "value"
  }
}
```

```bash
hcloud HSS ListSystemUserWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  remain_num
    integer    可继续添加的白名单数量
  limit_num
    integer    白名单数量上限
  data_list.[N].enterprise_project_name
    string    企业项目名称
  data_list.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].private_ip
    string    **参数解释**：
    服务器私有IP
    **取值范围**：
    字符长度1-128位
  data_list.[N].public_ip
    string    **参数解释**：
    弹性公网IP地址
    **取值范围**：
    字符长度1-256位，支持IPv4或IPv6格式（IPv4长度7-15位，IPv6长度15-39位）
  data_list.[N].system_user_name_list.[N]
    array<string>    系统用户名
  data_list.[N].update_time
    integer    更新时间，毫秒
  data_list.[N].remarks
    string    备注
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "enterprise_project_name": "所有项目",
      "host_id": "831a6c79-6964-43cd-a395-ff4c20e7152f",
      "host_name": "WINDOWS-COMPILE",
      "private_ip": "192.168.8.181",
      "public_ip": "100.1.1.1",
      "remarks": "22311",
      "system_user_name_list": [
        "1"
      ],
      "update_time": 1736161293304
    }
  ],
  "limit_num": 10,
  "remain_num": 1,
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
