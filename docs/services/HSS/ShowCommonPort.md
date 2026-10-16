# ShowCommonPort

呈现某一端口详细信息，如本地端口：80，类型：TCP，危险程度：正常，端口描述：常用于SSH(SecureShell)-远程登录协议，用于安全登录文件传输（SCP，SFTP）及端口重新定向。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/common-port-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    required    string    query    **参数解释**:
    资产类别
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机资产
    - container：容器资产
    
    **默认取值**:
    host
  --port
    required    integer    query    **参数解释**:
    端口号
    **约束限制**:
    不涉及
    **取值范围**:
    最小值1，最大值65535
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
```

## 请求示例

```bash
hcloud HSS ShowCommonPort --cli-profile=profileName --project_id=value --category=value --port=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  port
    integer    **参数解释**
    端口号
    **取值范围**
    最小值1，最大值65535
  type
    string    **参数解释**
    端口类型
    **取值范围**
    - TCP：TCP协议
    - UDP：UDP协议
    - TCP6：TCP6协议
    - UDP6：UDP6协议
  status
    string    **参数解释**
    状态
    **取值范围**
    - normal：正常
    - danger：危险
    - unknown：未知
  description
    string    **参数解释**
    中文描述
    **取值范围**
    字符长度1-256
  description_en
    string    **参数解释**
    英文描述
    **取值范围**
    字符长度1-256
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "木马AttackFTP、SatanzBackdoor",
  "description_en": "Trojan horses Attack FTP and Satanz Backdoor",
  "port": 666,
  "status": "normal",
  "type": "TCP"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
