# ShowAssetStatistic

资产统计信息，账号、端口、进程等。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/statistics`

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
  --host_id
    optional    string    query    **参数解释**:
    服务器的唯一标识ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
```

## 请求示例

```bash
hcloud HSS ShowAssetStatistic --cli-profile=profileName --project_id=value --category=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  account_num
    integer    **参数解释**：
    满足查询条件的资产（主机/容器）下的主机账号总数量
    **取值范围**：
    最小值0，最大值2147483647，单位：个
  port_num
    integer    **参数解释**：
    满足查询条件的资产（主机/容器）下的开放端口总数量
    **取值范围**：
    最小值0，最大值2147483647，单位：个
  process_num
    integer    **参数解释**：
    满足查询条件的资产（主机/容器）下的进程总数量
    **取值范围**：
    最小值0，最大值2147483647，单位：个
  app_num
    integer    **参数解释**：
    满足查询条件的资产（主机/容器）下已安装的软件总数量
    **取值范围**：
    最小值0，最大值2147483647，单位：个
  auto_launch_num
    integer    **参数解释**：
    满足查询条件的资产（主机/容器）下的自启动进程总数量
    **取值范围**：
    最小值0，最大值2147483647，单位：个
  web_framework_num
    integer    **参数解释**：
    满足查询条件的资产（主机/容器）下已部署的Web框架总数量
    **取值范围**：
    最小值0，最大值2147483647，单位：个
  web_site_num
    integer    **参数解释**：
    满足查询条件的资产（主机/容器）下已部署的Web站点总数量
    **取值范围**：
    最小值0，最大值2147483647，单位：个
  jar_package_num
    integer    **参数解释**：
    满足查询条件的资产（主机/容器）下的JAR包总数量
    **取值范围**：
    最小值0，最大值2147483647，单位：个
  kernel_module_num
    integer    **参数解释**：
    满足查询条件的资产（主机/容器）下已加载的内核模块总数量
    **取值范围**：
    最小值0，最大值2147483647，单位：个
  web_service_num
    integer    **参数解释**：
    满足查询条件的资产（主机/容器）下已部署的Web服务总数量
    **取值范围**：
    最小值0，最大值2147483647，单位：个
  web_app_num
    integer    **参数解释**：
    满足查询条件的资产（主机/容器）下已部署的Web应用总数量
    **取值范围**：
    最小值0，最大值2147483647，单位：个
  database_num
    integer    **参数解释**：
    满足查询条件的资产（主机/容器）下已部署的数据库总数量
    **取值范围**：
    最小值0，最大值2147483647，单位：个
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account_num": 5,
  "app_num": 5,
  "auto_launch_num": 5,
  "database_num": 1,
  "jar_package_num": 5,
  "kernel_module_num": 5,
  "port_num": 5,
  "process_num": 5,
  "web_app_num": 8,
  "web_framework_num": 5,
  "web_service_num": 2,
  "web_site_num": 5
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
