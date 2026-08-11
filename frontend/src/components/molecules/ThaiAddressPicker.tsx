import { useEffect, useState, useCallback } from 'react'
import { Select, Input } from '../atoms'
import { apiClient, ApiClientError } from '../../lib/api'
import { useToast } from '../../lib/useToast'
import { useI18n } from '../../i18n'
import { Country, Province, District, Subdistrict } from '../../types/master.types'

interface ThaiAddressPickerProps {
  value?: number | null
  onChange: (subdistrictId: number | null) => void
  /** Preloaded subdistrict (with district → province → country chain) for edit mode. */
  initial?: Subdistrict
}

/**
 * ThaiAddressPicker composes four Select atoms (Country / Province / District /
 * Subdistrict) plus a read-only Postal Code Input. The picker fetches each
 * dependent list from the geography endpoints and emits the selected
 * `subdistrict_id` via `onChange`. When `initial` is provided the picker
 * pre-populates the chain and loads sibling lists so users see the current
 * selection alongside alternatives.
 */
export function ThaiAddressPicker({ value, onChange, initial }: ThaiAddressPickerProps) {
  const { t, lang } = useI18n()
  const { showToast } = useToast()

  const [countries, setCountries] = useState<Country[]>([])
  const [provinces, setProvinces] = useState<Province[]>([])
  const [districts, setDistricts] = useState<District[]>([])
  const [subdistricts, setSubdistricts] = useState<Subdistrict[]>([])

  const [countryId, setCountryId] = useState<number | null>(initial?.district?.province?.country_id ?? null)
  const [provinceId, setProvinceId] = useState<number | null>(initial?.district?.province_id ?? null)
  const [districtId, setDistrictId] = useState<number | null>(initial?.district_id ?? null)
  const [subdistrictId, setSubdistrictId] = useState<number | null>(value ?? initial?.id ?? null)

  const [loadingCountries, setLoadingCountries] = useState(false)
  const [loadingProvinces, setLoadingProvinces] = useState(false)
  const [loadingDistricts, setLoadingDistricts] = useState(false)
  const [loadingSubdistricts, setLoadingSubdistricts] = useState(false)

  const label = useCallback(
    (name_en: string, name_th: string) => {
      const primary = lang === 'th' ? name_th : name_en
      const secondary = lang === 'th' ? name_en : name_th
      if (!secondary || secondary === primary) return primary
      return `${primary} • ${secondary}`
    },
    [lang],
  )

  const handleError = useCallback(
    (err: unknown) => {
      if (err instanceof ApiClientError) showToast(err.message, 'error')
      else showToast(t['error.unknown'], 'error')
    },
    [showToast, t],
  )

  // Initial fetch: countries + (if initial is present) sibling lists for the chain.
  useEffect(() => {
    let cancelled = false
    const load = async () => {
      try {
        setLoadingCountries(true)
        const cRes = await apiClient.get<{ data: Country[] }>('/api/countries')
        if (cancelled) return
        setCountries(cRes.data ?? [])

        if (initial?.district?.province?.country_id) {
          setLoadingProvinces(true)
          const pRes = await apiClient.get<{ data: Province[] }>(
            `/api/provinces?country_id=${initial.district.province.country_id}`,
          )
          if (cancelled) return
          setProvinces(pRes.data ?? [])
        }
        if (initial?.district?.province_id) {
          setLoadingDistricts(true)
          const dRes = await apiClient.get<{ data: District[] }>(
            `/api/districts?province_id=${initial.district.province_id}`,
          )
          if (cancelled) return
          setDistricts(dRes.data ?? [])
        }
        if (initial?.district_id) {
          setLoadingSubdistricts(true)
          const sRes = await apiClient.get<{ data: Subdistrict[] }>(
            `/api/subdistricts?district_id=${initial.district_id}`,
          )
          if (cancelled) return
          setSubdistricts(sRes.data ?? [])
        }
      } catch (err) {
        if (!cancelled) handleError(err)
      } finally {
        if (!cancelled) {
          setLoadingCountries(false)
          setLoadingProvinces(false)
          setLoadingDistricts(false)
          setLoadingSubdistricts(false)
        }
      }
    }
    load()
    return () => {
      cancelled = true
    }
    // Load once on mount; `initial` is treated as a one-shot bootstrap value.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const handleCountryChange = async (e: React.ChangeEvent<HTMLSelectElement>) => {
    const id = e.target.value ? Number(e.target.value) : null
    setCountryId(id)
    setProvinceId(null)
    setDistrictId(null)
    setSubdistrictId(null)
    setProvinces([])
    setDistricts([])
    setSubdistricts([])
    onChange(null)
    if (id == null) return
    try {
      setLoadingProvinces(true)
      const res = await apiClient.get<{ data: Province[] }>(`/api/provinces?country_id=${id}`)
      setProvinces(res.data ?? [])
    } catch (err) {
      handleError(err)
    } finally {
      setLoadingProvinces(false)
    }
  }

  const handleProvinceChange = async (e: React.ChangeEvent<HTMLSelectElement>) => {
    const id = e.target.value ? Number(e.target.value) : null
    setProvinceId(id)
    setDistrictId(null)
    setSubdistrictId(null)
    setDistricts([])
    setSubdistricts([])
    onChange(null)
    if (id == null) return
    try {
      setLoadingDistricts(true)
      const res = await apiClient.get<{ data: District[] }>(`/api/districts?province_id=${id}`)
      setDistricts(res.data ?? [])
    } catch (err) {
      handleError(err)
    } finally {
      setLoadingDistricts(false)
    }
  }

  const handleDistrictChange = async (e: React.ChangeEvent<HTMLSelectElement>) => {
    const id = e.target.value ? Number(e.target.value) : null
    setDistrictId(id)
    setSubdistrictId(null)
    setSubdistricts([])
    onChange(null)
    if (id == null) return
    try {
      setLoadingSubdistricts(true)
      const res = await apiClient.get<{ data: Subdistrict[] }>(`/api/subdistricts?district_id=${id}`)
      setSubdistricts(res.data ?? [])
    } catch (err) {
      handleError(err)
    } finally {
      setLoadingSubdistricts(false)
    }
  }

  const handleSubdistrictChange = (e: React.ChangeEvent<HTMLSelectElement>) => {
    const id = e.target.value ? Number(e.target.value) : null
    setSubdistrictId(id)
    onChange(id)
  }

  const countryOptions = [
    { value: '', label: t.selectCountry },
    ...countries.map(c => ({ value: String(c.id), label: label(c.name_en, c.name_th) })),
  ]
  const provinceOptions = [
    { value: '', label: t.selectProvince },
    ...provinces.map(p => ({ value: String(p.id), label: label(p.name_en, p.name_th) })),
  ]
  const districtOptions = [
    { value: '', label: t.selectDistrict },
    ...districts.map(d => ({ value: String(d.id), label: label(d.name_en, d.name_th) })),
  ]
  const subdistrictOptions = [
    { value: '', label: t.selectSubdistrict },
    ...subdistricts.map(s => ({ value: String(s.id), label: label(s.name_en, s.name_th) })),
  ]

  const selectedSubdistrict = subdistricts.find(s => s.id === subdistrictId) ?? initial
  const postalCode = selectedSubdistrict?.postal_code ?? ''

  return (
    <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
      <Select
        id="addr-country"
        label={t.country}
        options={countryOptions}
        value={countryId != null ? String(countryId) : ''}
        onChange={handleCountryChange}
        disabled={loadingCountries}
      />
      <Select
        id="addr-province"
        label={t.province}
        options={provinceOptions}
        value={provinceId != null ? String(provinceId) : ''}
        onChange={handleProvinceChange}
        disabled={loadingProvinces || countryId == null}
      />
      <Select
        id="addr-district"
        label={t.district}
        options={districtOptions}
        value={districtId != null ? String(districtId) : ''}
        onChange={handleDistrictChange}
        disabled={loadingDistricts || provinceId == null}
      />
      <Select
        id="addr-subdistrict"
        label={t.subdistrict}
        options={subdistrictOptions}
        value={subdistrictId != null ? String(subdistrictId) : ''}
        onChange={handleSubdistrictChange}
        disabled={loadingSubdistricts || districtId == null}
      />
      <Input
        id="addr-postal"
        label={t.postalCode}
        value={postalCode}
        readOnly
        placeholder="—"
      />
    </div>
  )
}
