# ListPodIdentityAssociations

该API用于获取集群下所有pod-identity关联。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/pod-identity-associations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
```

## 请求示例

```bash
hcloud CCE ListPodIdentityAssociations/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].uid
    string    **参数解释：**
    pod-identity关联的uid。
    **约束限制：**
    该值不可修改
    **取值范围：**
    不涉及
    **默认取值：**
    无
  [N].clusterId
    string    **参数解释：**
    pod-identity关联所属的集群id。
    **约束限制：**
    该值不可修改
    **取值范围：**
    不涉及
    **默认取值：**
    无
  [N].namespace
    string    **参数解释：**
    pod-identity关联所要绑定的serviceaccount所属的命名空间。
    **约束限制：**
    该值不可修改
    **取值范围：**
    不涉及
    **默认取值：**
    无
  [N].serviceAccount
    string    **参数解释：**
    pod-identity关联所要绑定的serviceaccount名称。
    **约束限制：**
    该值不可修改
    **取值范围：**
    不涉及
    **默认取值：**
    无
  [N].agencyName
    string    **参数解释：**
    pod-identity关联所要绑定的委托名称。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    无
  [N].tags.[N].key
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
  [N].tags.[N].value
    string    Value值。
    - 可以为空但不能缺省，最多支持255个字符
    - 可用UTF-8格式表示的汉字、字母、数字和空格
    - 支持部分特殊字符：_.:/=+-@
  [N].createdAt
    string    **参数解释：**
    pod-identity关联创建时间。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    无
  [N].modifiedAt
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

### 成功响应示例（HTTP 200）

```json
[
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
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
