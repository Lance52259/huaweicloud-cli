# ListTwoFactorLoginHost

查询双因子主机列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/setting/two-factor-login/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    默认10
  --offset
    required    integer    query    默认0
  --display_name
    optional    string    query    显示名称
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
  --host_name
    optional    string    query    主机名
```

## 请求示例

1. 执行 `hcloud HSS ListTwoFactorLoginHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListTwoFactorLoginHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "display_name": "value",
    "enterprise_project_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListTwoFactorLoginHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].host_id
    string    主机id
  data_list.[N].host_name
    string    主机名称
  data_list.[N].os_type
    string    操作系统类型，包含如下2种。
      - Linux ：Linux。
      - Windows ：Windows。
  data_list.[N].auth_switch
    boolean    是否开启双因子认证
  data_list.[N].auth_type
    string    认证类型
    - sms ： 短信邮件验证
    - code ： 验证码验证
  data_list.[N].topic_display_name
    string    主题别名
  data_list.[N].topic_urn
    string    主题唯一资源标识
  data_list.[N].outside_host
    boolean    是否为外部（非华为云）机器
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "auth_switch": false,
      "host_id": "09***d33-04e7-4803-aeeb-2e5b***9d7df",
      "host_name": "cce-test-liuyuan",
      "os_type": "Linux",
      "outside_host": false
    }
  ],
  "total_num": 40
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
