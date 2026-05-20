package jira

import "github.com/sprinklr/im-core/models"

func (j *JiraPlugin) buildPayloadFromTemplate(
	incident *models.Incident,
	templateData []byte,
) (map[string]any, error) {

	cfg, err := ParseTemplateConfig(templateData)
	if err != nil {
		return nil, err
	}

	ctx := j.buildContext(incident)

	payload, err := renderToMap(cfg.Template, ctx)
	if err != nil {
		return nil, err
	}

	return payload, nil
}
