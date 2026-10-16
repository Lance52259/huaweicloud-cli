# ShowProductdataOfferingInfos

查询产商品信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/product/productdata/offering-infos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    Region ID
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --site_code
    optional    string    query    站点信息：
      - HWC_CN ：中国站
      - HWC_HK ：国际站
      - HWC_EU : 欧洲站
```

## 请求示例

```bash
hcloud HSS ShowProductdataOfferingInfos --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].charging_mode
    string    计费模式
      - packet_cycle : 包周期
      - on_demand : 按需
  [N].is_auto_renew
    boolean    是否自动续费
  [N].version_info.{*}.[N].period_vals
    string    购买时长数值串，多个用逗号分隔，如1,2,3,4,5,6,7,8,9
  [N].version_info.{*}.[N].period_unit
    string    购买时长单位
      - year ：年
      - month ：月
      - day ：日
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "charging_mode": "packet_cycle",
    "is_auto_renew": false,
    "version_info": {
      "hss.version.enterprise": [
        {
          "period_unit": "month",
          "period_vals": "1,2,3,4,5,6,7,8,9"
        },
        {
          "period_unit": "year",
          "period_vals": "1,2,3,5"
        }
      ],
      "hss.version.premium": [
        {
          "period_unit": "month",
          "period_vals": "1,2,3,4,5,6,7,8,9"
        },
        {
          "period_unit": "year",
          "period_vals": "1,2,3,5"
        }
      ]
    }
  },
  {
    "charging_mode": "on_demand",
    "is_auto_renew": false,
    "version_info": {
      "hss.version.enterprise": [
        {
          "period_unit": "month",
          "period_vals": "1,2,3,4,5,6,7,8,9"
        },
        {
          "period_unit": "year",
          "period_vals": "1,2,3,5"
        }
      ]
    }
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
