# ListHbaInfoHistory

查询实例的客户端接入认证配置修改历史。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/hba-info/history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --end_time
    optional    string    query    **参数解释**:
    结束时间。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    默认当前时间（UTC时区）。
  --limit
    optional    integer    query    **参数解释**
    每页显示的条目数量。
    **约束限制**:
    不涉及。
    **取值范围**
    [1, 100]
    **默认值**
    10
  --offset
    optional    integer    query    **参数解释**
    偏移量。
    **约束限制**:
    不涉及。
    **取值范围**
    大于等于0。
    **默认值**
    0
  --start_time
    optional    string    query    **参数解释**:
    开始时间。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    默认当天0点（UTC时区）。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListHbaInfoHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListHbaInfoHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListHbaInfoHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hba_histories.[N].id
    string    **参数解释**:
    客户端接入认证修改记录的ID。
    **取值范围**:
    不涉及。
  hba_histories.[N].status
    string    **参数解释**:
    修改结果。
    **取值范围**:
     - success：已生效。
     - failed：未生效。
     - etting：设置中。
  hba_histories.[N].time
    string    **参数解释**:
    修改时间。
    **取值范围**:
    不涉及。
  hba_histories.[N].fail_reason
    string    **参数解释**:
    修改失败原因。
    **取值范围**:
    不涉及。
  hba_histories.[N].before_confs.[N].type
    string    **参数解释**:
    客户端连接类型。
    **取值范围**:
    - host：表示这条记录既接受一个普通的TCP/IP套接字连接，也接受一个经过SSL加密的TCP/IP套接字连接。
    - hostssl：表示这条记录只接受一个经过SSL加密的TCP/IP套接字连接。
    - hostnossl：表示这条记录只接受一个普通的TCP/IP套接字连接。
  hba_histories.[N].before_confs.[N].database
    string    **参数解释**:
    声明记录所匹配且允许访问的数据库，多租特性场景下该参数声明记录所匹配且允许访问的PDB。
    - 值replication表示如果请求一个复制连接，则匹配，但复制连接不表示任何特定的数据库。如需使用名为replication的数据库，需在database列使用记录“replication”作为数据库名。
    - 多租数据库下， 值replication_pdb1表示如果请求一个名为pdb1数据库的复制连接，则匹配成功。值replication方式只生效Non-PDB。
    - PDB复制连接生效配置方式为replication_[pdbname]，pdbname为用户创建PDB数据库时候的名字。
    - 如需使用名为replication_pdb1的数据库，需在database列使用记录“replication_pdb1”作为数据库名。
    
    **取值范围**:
    - all：表示该记录匹配所有数据库。
    - 特定的数据库名称或者用逗号分隔的数据库列表。
  hba_histories.[N].before_confs.[N].user
    string    **参数解释**:
    声明记录所匹配且允许访问的数据库用户。
    **取值范围**:
    - all：表明该记录匹配所有用户。
    - 特定的数据库用户名或者用逗号分隔的用户列表。
  hba_histories.[N].before_confs.[N].address
    string    **参数解释**:
    指定与记录匹配且允许访问的IP地址范围。
    **取值范围**:
    支持IPv4和IPv6，可以使用如下形式来表示：
    IP地址/掩码长度。例如，10.10.0.0/24、2001:250:250:250:250:250:250:175/128。
  hba_histories.[N].before_confs.[N].method
    string    **参数解释**:
    声明连接时使用的认证方法。
    **取值范围**:
    - reject：无条件地拒绝连接。常用于过滤某些主机。
    - md5：MD5加密算法安全性低，存在安全风险，不推荐使用，建议使用更安全的加密算法。默认不支持，可通过password_encryption_type参数配置。
    - sha256：要求客户端提供一个sha256算法加密的口令进行认证，该口令在传送过程中结合salt（服务器发送给客户端的随机数）的单向sha256加密，增强了安全性。
    - sm3：要求客户端提供一个sm3算法加密口令进行认证，该口令在传送过程中结合salt（服务器发送给客户端的随机数）的单向sm3加密，增加了安全性。
    - cert：客户端证书认证模式，此模式需进行SSL连接配置且需要客户端提供有效的SSL证书，不需要提供用户密码。cert认证方式只支持hostssl类型的规则。
  hba_histories.[N].after_confs.[N].type
    string    **参数解释**:
    客户端连接类型。
    **取值范围**:
    - host：表示这条记录既接受一个普通的TCP/IP套接字连接，也接受一个经过SSL加密的TCP/IP套接字连接。
    - hostssl：表示这条记录只接受一个经过SSL加密的TCP/IP套接字连接。
    - hostnossl：表示这条记录只接受一个普通的TCP/IP套接字连接。
  hba_histories.[N].after_confs.[N].database
    string    **参数解释**:
    声明记录所匹配且允许访问的数据库，多租特性场景下该参数声明记录所匹配且允许访问的PDB。
    - 值replication表示如果请求一个复制连接，则匹配，但复制连接不表示任何特定的数据库。如需使用名为replication的数据库，需在database列使用记录“replication”作为数据库名。
    - 多租数据库下， 值replication_pdb1表示如果请求一个名为pdb1数据库的复制连接，则匹配成功。值replication方式只生效Non-PDB。
    - PDB复制连接生效配置方式为replication_[pdbname]，pdbname为用户创建PDB数据库时候的名字。
    - 如需使用名为replication_pdb1的数据库，需在database列使用记录“replication_pdb1”作为数据库名。
    
    **取值范围**:
    - all：表示该记录匹配所有数据库。
    - 特定的数据库名称或者用逗号分隔的数据库列表。
  hba_histories.[N].after_confs.[N].user
    string    **参数解释**:
    声明记录所匹配且允许访问的数据库用户。
    **取值范围**:
    - all：表明该记录匹配所有用户。
    - 特定的数据库用户名或者用逗号分隔的用户列表。
  hba_histories.[N].after_confs.[N].address
    string    **参数解释**:
    指定与记录匹配且允许访问的IP地址范围。
    **取值范围**:
    支持IPv4和IPv6，可以使用如下形式来表示：
    IP地址/掩码长度。例如，10.10.0.0/24、2001:250:250:250:250:250:250:175/128。
  hba_histories.[N].after_confs.[N].method
    string    **参数解释**:
    声明连接时使用的认证方法。
    **取值范围**:
    - reject：无条件地拒绝连接。常用于过滤某些主机。
    - md5：MD5加密算法安全性低，存在安全风险，不推荐使用，建议使用更安全的加密算法。默认不支持，可通过password_encryption_type参数配置。
    - sha256：要求客户端提供一个sha256算法加密的口令进行认证，该口令在传送过程中结合salt（服务器发送给客户端的随机数）的单向sha256加密，增强了安全性。
    - sm3：要求客户端提供一个sm3算法加密口令进行认证，该口令在传送过程中结合salt（服务器发送给客户端的随机数）的单向sm3加密，增加了安全性。
    - cert：客户端证书认证模式，此模式需进行SSL连接配置且需要客户端提供有效的SSL证书，不需要提供用户密码。cert认证方式只支持hostssl类型的规则。
  total_count
    integer    **参数解释**:
    hba配置总数。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hba_histories": [
    {
      "after_confs": [
        {
          "address": "192.168.0.0/16",
          "database": "all",
          "method": "sha256",
          "type": "host",
          "user": "all"
        },
        {
          "address": "0.0.0.0/0",
          "database": "all",
          "method": "sha256",
          "type": "host",
          "user": "all"
        },
        {
          "address": "192.168.0.0/16",
          "database": "replication",
          "method": "sha256",
          "type": "host",
          "user": "all"
        },
        {
          "address": "192.168.1.1/12",
          "database": "replication",
          "method": "sm3",
          "type": "host",
          "user": "all"
        }
      ],
      "before_confs": [
        {
          "address": "192.168.0.0/16",
          "database": "all",
          "method": "sha256",
          "type": "host",
          "user": "all"
        },
        {
          "address": "0.0.0.0/0",
          "database": "all",
          "method": "sha256",
          "type": "host",
          "user": "all"
        },
        {
          "address": "192.168.0.0/16",
          "database": "replication",
          "method": "sha256",
          "type": "host",
          "user": "all"
        }
      ],
      "fail_reason": null,
      "id": "96a38cb9-c3e5-4d42-a3ed-21118a8fa84a",
      "status": "success",
      "time": "2025-09-04 01:19:52"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
