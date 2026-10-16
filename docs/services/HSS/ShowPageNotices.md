# ShowPageNotices

获取页面通知信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/setting/page-notices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --page_location
    optional    string    query    **参数解释**
    访问页面位置
    **取值范围**
    - hostMgmt：主机管理-云服务器
    - hostProtectQuota：主机管理-防护配额
    - containerNodeList：容器管理-容器节点管理
    - containerProtectQuota：容器管理-容器防护配额
    - containerMirror：容器管理-容器镜像
    - container：容器管理-容器
    - clusterAgent：容器管理-集群Agent管理
    - vulView：漏洞管理-漏洞视图
    - vulHostView：漏洞管理-主机视图
    - ransomwareProtection：勒索病毒防护
    - policyMgmt：策略管理
    - antiVirus：病毒查杀
    - hostAlarm：安全告警事件-主机安全告警
    - containerAlarm：安全告警事件-容器安全告警
```

## 请求示例

```bash
hcloud HSS ShowPageNotices --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].page_location
    string    页面位置
  data_list.[N].type
    string    通知类型，包含如下两种。
    - links：超链接
    - text：文本
  data_list.[N].content
    string    通知内容
  data_list.[N].title
    string    通知标题
  data_list.[N].url
    string    超链接
  data_list.[N].level
    string    **参数解释**
    通知等级
    **取值范围**
    - error：紧急
    - warn：重要
    - prompt：提示
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "content": "test",
      "level": "error",
      "page_location": "hssOverview",
      "title": "通知",
      "type": "links",
      "url": "string"
    }
  ],
  "total_num": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
