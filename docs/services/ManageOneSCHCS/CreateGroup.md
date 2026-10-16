# CreateGroup

创建VDC用户组。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://{endpoint}/rest/vdc/v3.2/vdcs/{vdc_id}/groups"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/vdc/v3.2/vdcs/{{vdc_id}}/groups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --group.name
    required    string    body    用户组名称，不能以数字开头。只能由英文字母（不区分大小写），中文，数字，中划线，下划线组成，且不能命名为admin、power_user、或guest。长度范围是1到64位。
  --group.bind_vdc_user
    optional    boolean    body    是否绑定 vdc_user 角色，枚举值：true和false，默认为true。为false时，表示不绑定 vdc_user 角色。
  --group.description
    optional    string    body    说明，不能包含<或者>字符。长度：0到255个字符。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "group": {
      "bind_vdc_user": true,
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CreateGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group": {
    "create_at": 0,
    "description": null,
    "display_name": "fdfdgfdf",
    "domain_id": null,
    "domain_name": null,
    "id": "2dd96cc1300740d68e23dfbb28d8be9a",
    "is_inherited": false,
    "name": "fdfdgfdf",
    "tag": null,
    "type": null,
    "vdc_id": null,
    "vdc_level": 0,
    "vdc_name": null
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
