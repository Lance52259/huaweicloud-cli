# UpdateBackupHostInfo

添加或修改远端备份服务器。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/wtp/backup-hosts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --backup_dir
    required    string    body    **参数解释**:
    备份路径
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值** :
    不涉及
  --backup_host_ip
    required    string    body    **参数解释**:
    备份服务器IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值** :
    不涉及
  --backup_host_port
    required    integer    body    **参数解释**:
    备份服务器端口
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值65535
    **默认取值** :
    不涉及
  --host_id
    required    string    body    **参数解释**:
    远端备份服务器的服务器ID，如果备份服务器之前不存在，则本次操作为新增，如果之前已存在，则本次操作为修改
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值** :
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS UpdateBackupHostInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS UpdateBackupHostInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "backup_dir": "string",
    "backup_host_ip": "string",
    "backup_host_port": 0,
    "host_id": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS UpdateBackupHostInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
