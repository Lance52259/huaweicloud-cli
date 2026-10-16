# ListHbaInfos

查询客户端接入认证配置。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/hba-info`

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
    不涉及
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --limit
    optional    integer    query    **参数解释**:
    每页显示的条目数量。
    **约束限制**:
    不涉及。
    **取值范围**:
    [1, 100]
    **默认值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    分页符。从第一条数据偏移offset页数据后开始查询。例如，该参数指定为1，limit指定为10，则只展示第11-20条数据。
    **约束限制**:
    不涉及。
    **取值范围**:
    [0, 2^31-1]
    **默认值**:
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListHbaInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListHbaInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListHbaInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hba_confs.[N].type
    string    **参数解释**:
    客户端连接类型。
    **取值范围**:
    - host：表示这条记录既接受一个普通的TCP/IP套接字连接，也接受一个经过SSL加密的TCP/IP套接字连接。
    - hostssl：表示这条记录只接受一个经过SSL加密的TCP/IP套接字连接。
    - hostnossl：表示这条记录只接受一个普通的TCP/IP套接字连接。
  hba_confs.[N].database
    string    **参数解释**:
    声明记录所匹配且允许访问的数据库，多租特性场景下该参数声明记录所匹配且允许访问的PDB。
    - 值replication表示如果请求一个复制连接，则匹配，但复制连接不表示任何特定的数据库。如需使用名为replication的数据库，需在database列使用记录“replication”作为数据库名。
    - 多租数据库下， 值replication_pdb1表示如果请求一个名为pdb1数据库的复制连接，则匹配成功。值replication方式只生效Non-PDB。
    - PDB复制连接生效配置方式为replication_[pdbname]，pdbname为用户创建PDB数据库时候的名字。
    - 如需使用名为replication_pdb1的数据库，需在database列使用记录“replication_pdb1”作为数据库名。
    
    **取值范围**:
    - all：表示该记录匹配所有数据库。
    - 特定的数据库名称或者用逗号分隔的数据库列表。
  hba_confs.[N].user
    string    **参数解释**:
    声明记录所匹配且允许访问的数据库用户。
    **取值范围**:
    - all：表明该记录匹配所有用户。
    - 特定的数据库用户名或者用逗号分隔的用户列表。
  hba_confs.[N].address
    string    **参数解释**:
    指定与记录匹配且允许访问的IP地址范围。
    **取值范围**:
    支持IPv4和IPv6，可以使用如下形式来表示：
    IP地址/掩码长度。例如，10.10.0.0/24、2001:250:250:250:250:250:250:175/128。
  hba_confs.[N].method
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
    [0, 2^31-1]，取决于实际查询大小。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hba_confs": [
    {
      "address": "0.0.0.0/0",
      "database": "all",
      "method": "sha256",
      "type": "host",
      "user": "all"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
