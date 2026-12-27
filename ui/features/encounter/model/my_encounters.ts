import { Encounter as EncounterProto } from '@generated/proto/common';
import i18n from '@i18n/config';
import { Encounter } from '@sim/raid/encounter';

export const newEncounterProto = (): EncounterProto =>
	EncounterProto.create({ ...Encounter.defaultEncounterProto(), name: i18n.t('settings_tab.encounter.new_encounter') });
