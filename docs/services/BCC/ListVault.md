# ListVault

列举存储库

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/backup/vaults`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --compliance_id
    optional    string    query    合规id
  --enterprise_project_id
    optional    string    query    企业项目id或all_granted_eps，all_granted_eps表示查询用户有权限的所有企业项目id
  --limit
    optional    integer    query    每页显示条目数，正整数
  --object_type
    optional    string    query    存储库存储类型，server云服务器，disk磁盘，turbo，workspace云空间，vmware，rds，file
  --offset
    optional    integer    query    偏移值,正整数
  --policy_id
    optional    string    query    策略ID
  --protect_type
    optional    string    query    存储库保护类型，backup：备份，replication：复制
  --region_id
    optional    string    query    归属region
  --resource_ids
    optional    string    query    资源id，支持多资源，以英文逗号分隔
  --status
    optional    string    query    状态，available可用，lock锁定，frozen冻结，error错误，deleting删除中
```

## 请求示例

1. 执行 `hcloud BCC ListVault --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ListVault --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "compliance_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "object_type": "value",
    "offset": 1,
    "policy_id": "value",
    "protect_type": "value",
    "region_id": "value",
    "resource_ids": "value",
    "status": "value"
  }
}
```

```bash
hcloud BCC ListVault --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vaults.[N].id
    string    存储库ID
  vaults.[N].resource_name
    string    存储库名称
  vaults.[N].provider
    string    存储库提供云服务，CBR
  vaults.[N].region_id
    string    地域id
  vaults.[N].domain_id
    string    租户id
  vaults.[N].project_id
    string    项目ID
  vaults.[N].enterprise_project_id
    string    企业项目id，默认为‘0’。
  vaults.[N].created
    string    创建时间
  vaults.[N].resource_detail.spec_code
    string    规格编码。
  vaults.[N].resource_detail.cross_account
    boolean    是否跨账号
  vaults.[N].resource_detail.charging_mode
    string    创建模式，按需：post_paid，包周期：pre_paid，默认为post_paid
  vaults.[N].resource_detail.object_type
    string    对象类型：云服务器（server），云硬盘（disk），文件系统（turbo），云桌面（workspace），VMware（vmware），关系型数据库（rds），文件（file）
  vaults.[N].resource_detail.protect_type
    string    保护类型：备份（backup）、复制(replication)。
  vaults.[N].resource_detail.policy_ids.[N]
    array<string>    存储库关联的保护策略id
  vaults.[N].resource_detail.used
    string    已使用容量，单位MB
  vaults.[N].resource_detail.bind_rules
    string    绑定规则
  vaults.[N].resource_detail.size
    integer    容量，单位GB
  vaults.[N].resource_detail.vault_resources.[N]
    array<string>    存储库资源列表
  vaults.[N].resource_detail.cross_account_urn
    string    跨账号URN
  vaults.[N].resource_detail.provider_id
    string    存储库资源类型id
  vaults.[N].resource_detail.locked
    boolean    是否已锁定
  vaults.[N].resource_detail.auto_expand
    boolean    是否开启存储库自动扩容能力（只支持按需存储库）。
  vaults.[N].resource_detail.is_multi_az
    boolean    存储库是否多az
  vaults.[N].resource_detail.protect_status.[N]
    array<string>    保护状态
  vaults.[N].resource_detail.status
    string    status
  vaults.[N].resource_label.[N].key
    string    键。
    
    key最大长度为36个字符。
    
    key不能为空字符串。
    
    key前后空格会被丢弃。
    
    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    
    [key只能由中文，字母，数字，“-”，“_”组成。](tag:hws,hws_hk,fcs_vm,ctc)  
    [key只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt,tm)
  vaults.[N].resource_label.[N].value
    string    值。
    
    添加标签时value值必选，删除标签时value值可选。
    
    value最大长度为43个字符。
    
    value可以为空字符串。
    
    value前后的空格会被丢弃。
    
    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    
    [value只能由中文，字母，数字，“-”，“_”，“.”组成。](tag:hws,hws_hk,fcs_vm,ctc)
    [value只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt,tm)
  count
    integer    存储库个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 15,
  "vaults": [
    {
      "created": "2024-06-25T02:09:38.736346Z",
      "domain_id": "06dde4de1800d3f50f52c002xxxxxxxx",
      "enterprise_project_id": "0",
      "id": "17e6427c-0487-4f31-8c09-2c8a17a84711",
      "project_id": "06dde4de1800d3f50f52c002xxxxxxxx",
      "provider": "cbr",
      "region_id": "region-xx",
      "resource_detail": {
        "auto_expand": true,
        "bind_rules": null,
        "charging_mode": "post_paid",
        "cross_account": false,
        "cross_account_urn": null,
        "is_multi_az": false,
        "locked": false,
        "policy_ids": null,
        "protect_status": null,
        "provider_id": "d1603440-187d-4516-af25-121250c7cc97",
        "size": 100,
        "spec_code": "vault.backup.volume.normal",
        "status": "error",
        "vault_resources": [
          "f37516d9-966c-4da5-8a83-2df57fdb1604"
        ]
      },
      "resource_label": null,
      "resource_name": "vault-2808"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
