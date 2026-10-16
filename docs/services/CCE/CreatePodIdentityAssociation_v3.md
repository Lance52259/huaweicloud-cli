# CreatePodIdentityAssociation

该API用于创建pod-identity关联，将容器集群serviceaccount与IAM委托绑定。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/pod-identity-associations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --agencyName
    required    string    body    **参数解释：**
    pod-identity关联所要绑定的委托名称，委托可以是一般委托或信任委托。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    无
  --namespace
    required    string    body    **参数解释：**
    pod-identity关联所要绑定的serviceaccount所属的命名空间。
    **约束限制：**
    该值不可修改
    **取值范围：**
    不涉及
    **默认取值：**
    无
  --serviceAccount
    required    string    body    **参数解释：**
    pod-identity关联所要绑定的serviceaccount名称。
    **约束限制：**
    同一个serviceaccount最多创建一条pod-identity关联记录，不支持创建多个
    **取值范围：**
    不涉及
    **默认取值：**
    无
  --tags.[N].key
    optional    string    body    **参数解释：**
    Key值。
    **约束限制：**
    不涉及
    **取值范围：**
    - 不能为空且首尾不能包含空格，最多支持128个字符
    - 可用UTF-8格式表示的任意语种字母、数字和空格
    - 支持部分特殊字符：_.:=+-@
    - 不能以"\_sys\_"开头
    
    **默认取值：**
    不涉及
  --tags.[N].value
    optional    string    body    Value值。
    - 可以为空但不能缺省，最多支持255个字符
    - 可用UTF-8格式表示的汉字、字母、数字和空格
    - 支持部分特殊字符：_.:/=+-@
```

## 请求示例

1. 执行 `hcloud CCE CreatePodIdentityAssociation/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE CreatePodIdentityAssociation/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agencyName": "value",
    "namespace": "value",
    "serviceAccount": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE CreatePodIdentityAssociation/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  uid
    string    **参数解释：**
    pod-identity关联的uid。
    **约束限制：**
    该值不可修改
    **取值范围：**
    不涉及
    **默认取值：**
    无
  clusterId
    string    **参数解释：**
    pod-identity关联所属的集群id。
    **约束限制：**
    该值不可修改
    **取值范围：**
    不涉及
    **默认取值：**
    无
  namespace
    string    **参数解释：**
    pod-identity关联所要绑定的serviceaccount所属的命名空间。
    **约束限制：**
    该值不可修改
    **取值范围：**
    不涉及
    **默认取值：**
    无
  serviceAccount
    string    **参数解释：**
    pod-identity关联所要绑定的serviceaccount名称。
    **约束限制：**
    该值不可修改
    **取值范围：**
    不涉及
    **默认取值：**
    无
  agencyName
    string    **参数解释：**
    pod-identity关联所要绑定的委托名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    无
  tags.[N].key
    string    **参数解释：**
    Key值。
    **约束限制：**
    不涉及
    **取值范围：**
    - 不能为空且首尾不能包含空格，最多支持128个字符
    - 可用UTF-8格式表示的任意语种字母、数字和空格
    - 支持部分特殊字符：_.:=+-@
    - 不能以"\_sys\_"开头
    
    **默认取值：**
    不涉及
  tags.[N].value
    string    Value值。
    - 可以为空但不能缺省，最多支持255个字符
    - 可用UTF-8格式表示的汉字、字母、数字和空格
    - 支持部分特殊字符：_.:/=+-@
  createdAt
    string    **参数解释：**
    pod-identity关联创建时间。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    无
  modifiedAt
    string    **参数解释：**
    pod-identity关联最近一次更新时间。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    无
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "agencyName": "example-agency",
  "clusterId": "402358e8-2e3a-4531-bae7-fe9cbxxxxxx1",
  "createdAt": "",
  "modifiedAt": "",
  "namespace": "example-namespace",
  "serviceAccount": "example-serviceaccount",
  "tags": [
    {
      "key": "example-tag-key",
      "value": "example-tag-val"
    }
  ],
  "uid": "402358e8-2e3a-4531-bae7-fe9cbxxxxxx1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
