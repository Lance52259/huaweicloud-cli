# ListGeneralImageVulOperations

查看镜像漏洞的历史处置记录。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/vulnerability/handle-history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_type
    required    string    query    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - local：本地镜像
    - registry：仓库镜像
    
    **默认取值**:
    不涉及
  --vul_id
    required    string    query    **参数解释**:
    漏洞id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --app_name
    optional    string    query    **参数解释**:
    应用名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --app_version
    optional    string    query    **参数解释**:
    应用版本
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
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
  --handle_type
    optional    string    query    **参数解释**:
    操作类型
    **约束限制**:
    不涉及
    **取值范围**:
    - ignore：忽略
    - not_ignore:：取消忽略
    - add_to_whitelist：加入白名单
    
    **默认取值**:
    不涉及
  --image_id
    optional    string    query    **参数解释**:
    镜像id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --image_name
    optional    string    query    **参数解释**:
    镜像名称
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
  --remark
    optional    string    query    **参数解释**:
    备注
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --status
    optional    string    query    **参数解释**:
    漏洞当前状态
    **约束限制**:
    不涉及
    **取值范围**:
    - vul_status_unfix：未处理
    - vul_status_ignored：已忽略
    
    **默认取值**:
    不涉及
  --user_name
    optional    string    query    **参数解释**:
    处理用户名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListGeneralImageVulOperations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListGeneralImageVulOperations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "app_version": "value",
    "enterprise_project_id": "value",
    "handle_type": "value",
    "image_id": "value",
    "image_name": "value",
    "image_type": "value",
    "limit": 1,
    "offset": 1,
    "remark": "value",
    "status": "value",
    "user_name": "value",
    "vul_id": "value"
  }
}
```

```bash
hcloud HSS ListGeneralImageVulOperations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].image_id
    string    **参数解释**：
    镜像id
    **取值范围**：
    字符长度0-128位
  data_list.[N].image_name
    string    **参数解释**：
    镜像名称
    **取值范围**：
    字符长度0-128位
  data_list.[N].user_name
    string    **参数解释**：
    处置用户名称
    **取值范围**：
    字符长度0-256位
  data_list.[N].handle_time
    integer    处置时间，时间单位：毫秒（ms）
  data_list.[N].handle_type
    string    **参数解释**：
    操作类型
    **取值范围**：
    - ignore：忽略
    - not_ignore：取消忽略
    - add_to_whitelist：加入白名单
  data_list.[N].status
    string    **参数解释**：
    漏洞当前状态
    **取值范围**：
    - vul_status_unfix：未处理
    - vul_status_ignored：已忽略
  data_list.[N].app_name
    string    **参数解释**：
    软件名称
    **取值范围**：
    字符长度0-256位
  data_list.[N].app_version
    string    **参数解释**：
    软件版本
    **取值范围**：
    字符长度0-256位
  data_list.[N].app_path
    string    **参数解释**：
    软件路径
    **取值范围**：
    字符长度0-256位
  data_list.[N].remark
    string    **参数解释**：
    备注
    **取值范围**：
    字符长度0-256位
  data_list.[N].image_digest
    string    **参数解释**：
    镜像标识
    **取值范围**：
    字符长度0-256位
  data_list.[N].image_version
    string    **参数解释**：
    镜像版本
    **取值范围**：
    字符长度0-256位
  data_list.[N].agent_id
    string    **参数解释**：
    Agent ID
    **取值范围**：
    字符长度0-512位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "xxx",
      "app_name": "async-http-client",
      "app_path": "/usr/local/bin/mysqld",
      "app_version": "1.7.17",
      "handle_time": 1736473343218,
      "handle_type": "ignore",
      "image_digest": "xxx",
      "image_id": "123456",
      "image_name": "image",
      "image_version": "xxx",
      "remark": "本次修复了1个应用漏洞，作为记录便于查看",
      "status": "vul_status_unfix",
      "user_name": "scc_hss_g00840938_01"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
