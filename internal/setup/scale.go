package setup

import "fmt"

var scaleCatalog = map[Scale]ScaleInfo{
	ScaleSmall: {
		Scale:     ScaleSmall,
		Label:     "Small",
		Summary:   "単一サービス・小さなチーム・外部連携が少ない構成向け",
		WhenToUse: "1ファイルに集約できる内容を無理に分割せず、最小限の設計文書で素早く始めたい場合",
		CoreDocs: []string{
			"README.md", "requirements.md", "usecases.md", "architecture.md",
			"constraints.md", "implementation.md", "specs/implementation.md", "adr/ADR_INDEX.md",
		},
	},
	ScaleMiddle: {
		Scale:     ScaleMiddle,
		Label:     "Middle",
		Summary:   "複数モジュール・複数担当者・外部サービスや永続化がある構成向け",
		WhenToUse: "Small の文書に加え、ドメインモデル・API/データ契約・テスト方針を分離したい場合",
		CoreDocs: []string{
			"README.md", "requirements.md", "usecases.md", "domain-model.md",
			"architecture.md", "contracts.md", "constraints.md", "testing.md",
			"implementation.md", "specs/implementation.md", "adr/ADR_INDEX.md",
		},
	},
	ScaleLarge: {
		Scale:     ScaleLarge,
		Label:     "Large",
		Summary:   "複数実行環境・高い可用性/安全性要求・複数チーム向け",
		WhenToUse: "Middle の文書に加え、セキュリティ・運用・トレーサビリティを独立文書で追跡したい場合",
		CoreDocs: []string{
			"README.md", "requirements.md", "usecases.md", "domain-model.md",
			"architecture.md", "contracts.md", "constraints.md", "security.md",
			"operations.md", "testing.md", "traceability.md", "implementation.md",
			"specs/implementation.md", "adr/ADR_INDEX.md",
		},
	},
}

// AllScales returns scales ordered from smallest to largest.
func AllScales() []Scale {
	return []Scale{ScaleSmall, ScaleMiddle, ScaleLarge}
}

// GetScaleInfo returns metadata for the given scale.
func GetScaleInfo(s Scale) (ScaleInfo, error) {
	info, ok := scaleCatalog[s]
	if !ok {
		return ScaleInfo{}, fmt.Errorf("unknown scale %q", s)
	}
	return info, nil
}

// RecommendScale derives a scale recommendation and rationale from SCALE_GUIDE criteria.
func RecommendScale(a ScaleAssessment) (Scale, string) {
	if a.MultiEnvOrTeam || a.HighAvailabilitySecurity {
		reasons := make([]string, 0, 2)
		if a.MultiEnvOrTeam {
			reasons = append(reasons, "複数実行環境・複数チームでの変更調整")
		}
		if a.HighAvailabilitySecurity {
			reasons = append(reasons, "高可用性・セキュリティ・障害/追跡性要求")
		}
		return ScaleLarge, fmt.Sprintf("Large 推奨: %s が必要なため、security / operations / traceability を独立管理します。", joinJapanese(reasons))
	}
	if a.MultiModuleOrMaintainer || a.ExternalOrPersistence {
		reasons := make([]string, 0, 2)
		if a.MultiModuleOrMaintainer {
			reasons = append(reasons, "複数モジュール・複数担当者での境界明確化")
		}
		if a.ExternalOrPersistence {
			reasons = append(reasons, "外部サービス連携や永続化・契約管理")
		}
		return ScaleMiddle, fmt.Sprintf("Middle 推奨: %s があるため、domain-model / contracts / testing を分離します。", joinJapanese(reasons))
	}
	return ScaleSmall, "Small 推奨: 迷う場合は最小構成から始め、不足が明らかになった段階で Middle / Large へ移行できます。"
}

func joinJapanese(parts []string) string {
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	default:
		out := parts[0]
		for _, p := range parts[1:] {
			out += "・" + p
		}
		return out
	}
}
