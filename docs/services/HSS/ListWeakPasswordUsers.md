# ListWeakPasswordUsers

查询弱口令检测结果列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/weak-password-users`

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
  --host_id
    optional    string    query    **参数解释**:
    主机ID，不赋值时，查租户所有主机
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
    **默认取值**:
    不涉及
  --host_ip
    optional    string    query    **参数解释**:
    服务器IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --user_name
    optional    string    query    **参数解释**:
    弱口令账号名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-32位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListWeakPasswordUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListWeakPasswordUsers --skeleton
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
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "user_name": "value"
  }
}
```

```bash
hcloud HSS ListWeakPasswordUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    弱口令总数
    **取值范围**:
    不涉及
  data_list.[N].host_id
    string    **参数解释**:
    主机ID
    **取值范围**:
    不涉及
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    不涉及
  data_list.[N].host_ip
    string    **参数解释**:
    服务器IP（私有IP），为兼容用户使用，不删除此字段
    **取值范围**:
    不涉及
  data_list.[N].private_ip
    string    **参数解释**:
    服务器私有IP
    **取值范围**:
    不涉及
  data_list.[N].public_ip
    string    **参数解释**:
    服务器公网IP
    **取值范围**:
    不涉及
  data_list.[N].update_time
    integer    **参数解释**:
    最近扫描时间，时间戳单位：毫秒
    **取值范围**:
    不涉及
  data_list.[N].weak_pwd_accounts.[N].user_name
    string    **参数解释**:
    弱口令账号名称
    **取值范围**:
    不涉及
  data_list.[N].weak_pwd_accounts.[N].service_type
    string    **参数解释**:
    账号类型
    **取值范围**:
    - system : 系统账号
    - mysql : mysql账号
    - redis : redis账号
    - tomcat : tomcat账号
    - ftp : ftp账号
  data_list.[N].weak_pwd_accounts.[N].duration
    integer    **参数解释**:
    弱口令使用时长，单位天
    **取值范围**:
    不涉及
  data_list.[N].weak_pwd_accounts.[N].desensitized_weak_passwords
    string    **参数解释**:
    脱敏弱口令
    **取值范围**:
    不涉及
  data_list.[N].weak_pwd_accounts.[N].suggestion
    string    **参数解释**:
    修改建议
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "host_id": "caa958adxxxxxxa481",
      "host_ip": "192.168.0.8",
      "host_name": "ubuntu1",
      "private_ip": "192.168.0.8",
      "public_ip": "100.85.85.85",
      "update_time": 0,
      "weak_pwd_accounts": [
        {
          "desensitized_weak_passwords": "$a****1**",
          "duration": 2147483647,
          "service_type": "system",
          "suggestion": "The Password should contain the following character types: uppercase letters, lowercase letters, digits, and special characters.",
          "user_name": "localhost1"
        }
      ]
    },
    {
      "host_id": "caa958adxxxxxxa482",
      "host_ip": "192.168.0.9",
      "host_name": "ubuntu2",
      "private_ip": "192.168.0.8",
      "public_ip": "",
      "update_time": 0,
      "weak_pwd_accounts": [
        {
          "desensitized_weak_passwords": "*******",
          "duration": 2147483647,
          "service_type": "system",
          "suggestion": "The minimum number of characters in a password should not be smaller than 8",
          "user_name": "localhost2"
        }
      ]
    }
  ],
  "total_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
