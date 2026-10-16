# ListAddressGroupsDependency

当您的IP地址组被网络ACL和安全组资源关联时，您可以通过调用该接口查询IP地址组关联的网络ACL或安全组的资源ID和名称。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/list-address-groups-dependency`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**：
    用IP地址组所属的企业项目ID过滤。
    **取值范围**：
    不涉及。
  --id
    optional    string    query    **参数解释**：
    用IP地址组的资源ID过滤。
    **取值范围**：
    不涉及。
```

## 请求示例

```bash
hcloud VPC ListAddressGroupsDependency/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：
    请求ID。
    **取值范围**：
    不涉及。
  address_groups.[N].id
    string    **参数解释**：
    IP地址组的资源ID。IP地址组创建成功后，会生成一个IP地址组 ID，是IP地址组对应的唯一标识。
    **取值范围**：
    带“-”的标准UUID格式。
  address_groups.[N].enterprise_project_id
    string    **参数解释**：
    IP地址组所属的企业项目ID。
    **取值范围**：
    最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  address_groups.[N].dependency.[N].type
    string    **参数解释**：
    IP地址组关联的资源类型。
    **取值范围**：
    - sg：IP地址组关联的安全组。
    - acl：IP地址组关联的网络ACL。
  address_groups.[N].dependency.[N].instance_id
    string    **参数解释**：
    IP地址组关联资源的ID。
    **取值范围**：
    带“-”的标准UUID格式。
  address_groups.[N].dependency.[N].instance_name
    string    **参数解释**：
    IP地址组关联资源的名称。
    **取值范围**：
    1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）。
  page_info.previous_marker
    string    当前页第一条记录
  page_info.current_count
    integer    当前页总数
  page_info.next_marker
    string    当前页最后一条记录，最后一页时无next_marker字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "address_groups": [
    {
      "dependency": [
        {
          "instance_id": "8197f5f0-4b73-40c6-b041-8b97271afaef",
          "instance_name": "fw-test",
          "type": "acl"
        },
        {
          "instance_id": "9a644a13-198f-4f34-b2ab-227632131f71",
          "instance_name": "sg-test",
          "type": "sg"
        }
      ],
      "enterprise_project_id": "0",
      "id": "551691cf-400a-43f2-8e12-576c34558e52"
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "551691cf-400a-43f2-8e12-576c34558e52"
  },
  "request_id": "8ede499276cf61d82bea7afde3ace82d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
