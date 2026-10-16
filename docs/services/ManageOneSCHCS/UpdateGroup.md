# UpdateGroup

更新用户组。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.2/groups/2ab7110a69b24b91861264b62ab36e23"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|90次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc/v3.2/groups/{{group_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    用户组id。
  --group.description
    optional    string    body    说明，不能包含<或者>字符。长度：0到255个字符。
  --group.name
    optional    string    body    用户组名称，不能以数字开头。只能由英文字母（不区分大小写），中文，数字，中划线，下划线组成，且不能命名为admin、power_user、或guest。长度范围是1到64位。
```

## 请求示例

```bash
hcloud ManageOneSCHCS UpdateGroup --cli-profile=profileName --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
