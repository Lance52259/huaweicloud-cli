# BatchCreateAndDeleteVaultTags

为指定实例批量添加或删除标签
一个资源上最多有10个标签。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/vault/{{vault_id}}/tags/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vault_id
    required    string    path    资源id
  --action
    required    string    body    操作标识：仅限于create（创建）、delete（删除）
  --sys_tags.[N].key
    optional    string    body    键。 
    系统标签的key，从白名单中取，不能随意定义。
    目前仅支持 _sys_enterprise_project_id字段，对应 的value为企业项目ID。
  --sys_tags.[N].value
    optional    string    body    值。 
    目前仅会用到企业项目ID，其中默认的企业项目ID为“0”。
  --tags.[N].key
    optional    string    body    键。
    key最大长度为36个字符。
    key不能为空字符串。
    key前后空格会被丢弃。
    key不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    [key只能由中文，字母，数字，“-”，“_”组成。](tag:hws,hws_hk,fcs_vm,ctc)  
    [key只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt,tm)
    创建时如果请求体中存在重复key则报错。
    创建时，不允许重复key，如果数据库存在就覆盖。
    删除时，允许重复key。
    删除时，如果删除的标签不存在，默认处理成功,删除时不对标签字符集范围做校验。
    删除时tags结构体不能缺失，key不能为空，或者空字符串。
  --tags.[N].value
    optional    string    body    值。
    添加标签时value值必选，删除标签时value值可选。
    value最大长度为43个字符。
    value可以为空字符串。
    value前后的空格会被丢弃。
    value不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。
    [value只能由中文，字母，数字，“-”，“_”，“.”组成。](tag:hws,hws_hk,fcs_vm,ctc)
    [value只能由字母，数字，“_”，“-”组成。](tag:dt,ocb,tlf,sbc,g42,hcso_dt,tm)
```

## 请求示例

1. 执行 `hcloud CBR BatchCreateAndDeleteVaultTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR BatchCreateAndDeleteVaultTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "sys_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "vault_id": "value"
  }
}
```

```bash
hcloud CBR BatchCreateAndDeleteVaultTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
